package redis

import (
	"errors"
	"math"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

const (
	oneWeekInSeconds = 7 * 24 * 60 * 60
	scorePerVote     = 432 // 每一票是多少分
)

var (
	ErrVoteTimeExpired = errors.New("投票时间已过期")
	ErrVoteNotRepeat   = errors.New("不允许重复投票")
)

func PostVote(c *gin.Context, userID, postID string, v float64) error {
	// 1. 判断投票限制
	// 从redis中获取帖子发布时间
	postTime := client.ZScore(c, getRedisKey(KeyPostTimeZSet), postID).Val()
	if float64(time.Now().Unix())-postTime > oneWeekInSeconds {
		return ErrVoteTimeExpired
	}
	// 2. 更新分数
	// 先获取当前用户给当前帖子的投票记录
	ov := client.ZScore(c, getRedisKey(KeyPostVotedZSetPre+postID), userID).Val()
	// 如果这一次投票的值和之前保存的值一致则不允许重复投票
	if v == ov {
		return ErrVoteNotRepeat
	}
	var dir float64
	if v > ov {
		dir = 1
	} else {
		dir = -1
	}
	diff := math.Abs(ov - v) // 计算两次投票的差值
	pipeline := client.TxPipeline()
	pipeline.ZIncrBy(c, getRedisKey(KeyPostScoreZSet), dir*diff*scorePerVote, postID)
	// 3. 记录用户为该帖子投票的数据
	if v == 0 {
		pipeline.ZRem(c, getRedisKey(KeyPostVotedZSetPre+postID), postID)
	} else {
		pipeline.ZAdd(c, getRedisKey(KeyPostVotedZSetPre+postID), redis.Z{
			Score:  v,
			Member: userID,
		})
	}
	_, err := pipeline.Exec(c)
	return err
}

func CreatePost(c *gin.Context, id, communityID int64) error {
	// 通过事物控制，redis中帖子投票要么成功要么失败
	pipeline := client.TxPipeline()
	// 帖子时间
	pipeline.ZAdd(c, getRedisKey(KeyPostTimeZSet), redis.Z{
		Score:  float64(time.Now().Unix()),
		Member: id,
	})
	// 帖子分数
	pipeline.ZAdd(c, getRedisKey(KeyPostScoreZSet), redis.Z{
		Score:  float64(time.Now().Unix()),
		Member: id,
	})
	// 将帖子id加入社区的set中
	cKey := getRedisKey(KeyCommunitySetPre + strconv.Itoa(int(communityID)))
	pipeline.SAdd(c, cKey, id)
	//if err != nil {
	//	zap.L().Error("redis create post failed", zap.Error(err))
	//}
	_, err := pipeline.Exec(c)
	return err
}
