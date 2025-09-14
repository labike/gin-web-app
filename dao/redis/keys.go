package redis

// redis key
const (
	KeyPrefix           = "gin_webapp:"
	KeyPostTimeZSet     = "post:time"   // zset帖子及发布时间
	KeyPostScoreZSet    = "post:score"  // zset帖子及投票分数
	KeyPostVotedZSetPre = "post:voted:" // zset记录用户及投票类型,参数是post id
	KeyCommunitySetPre  = "community:"  // set类型保存每个社区下帖子id
)

func getRedisKey(key string) string {
	return KeyPrefix + key
}
