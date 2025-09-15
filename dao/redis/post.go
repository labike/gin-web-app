package redis

import (
	"gin-demo/models"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func getIDsFromKey(c *gin.Context, key string, pageNo, pageSize int64) ([]string, error) {
	start := (pageNo - 1) * pageSize
	end := start + pageSize - 1
	return client.ZRevRange(c, key, start, end).Result()
}

func GetPostIDsInOrder(c *gin.Context, p *models.ParamPostList) ([]string, error) {
	// 从redis查询id的帖子
	key := getRedisKey(KeyPostTimeZSet)
	if p.Order == models.OrderScore {
		key = getRedisKey(KeyPostScoreZSet)
	}
	return getIDsFromKey(c, key, p.PageNo, p.PageSize)
}

func GetPostVoteData(c *gin.Context, ids []string) (data []int64, err error) {
	//data = make([]int64, len(ids))
	//for _, id := range ids {
	//	key := getRedisKey(KeyPostVotedZSetPre + id)
	//	v := client.ZCount(key, "1", "1").Val()
	//	data = append(data, v)
	//}

	pipeline := client.Pipeline()
	for _, id := range ids {
		key := getRedisKey(KeyPostVotedZSetPre + id)
		pipeline.ZCount(c, key, "1", "1")
	}
	cmders, err := pipeline.Exec(c)
	if err != nil {
		return nil, err
	}
	data = make([]int64, 0, len(cmders))
	for _, cmder := range cmders {
		v := cmder.(*redis.IntCmd).Val()
		data = append(data, v)
	}
	return
}

// 根据ids按照社区查找帖子列表
func GetCommunityPostList(c *gin.Context, p *models.ParamPostList) ([]string, error) {
	orderKey := getRedisKey(KeyPostTimeZSet)
	if p.Order == models.OrderScore {
		orderKey = getRedisKey(KeyPostScoreZSet)
	}
	// 使用zinterstore把分区的帖子set和帖子分数的zset生成一个新的zset
	cKey := getRedisKey(KeyCommunitySetPre + strconv.Itoa(int(p.CommunityID)))
	// 利用缓存key减少zinterstore执行的次数
	// 针对新的zset按之前的逻辑取数据
	key := orderKey + strconv.Itoa(int(p.CommunityID))
	if client.Exists(c, key).Val() < 1 {
		// 不存在，需要计算
		pipeline := client.Pipeline()
		client.ZInterStore(c, key, &redis.ZStore{
			Aggregate: "MAX",
			Keys:      []string{cKey, orderKey},
		})
		pipeline.Expire(c, key, 60*time.Second)
		_, err := pipeline.Exec(c)
		if err != nil {
			return nil, err
		}
	}

	return getIDsFromKey(c, key, p.PageNo, p.PageSize)
}
