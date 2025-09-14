package logic

import (
	"gin-demo/dao/redis"
	"gin-demo/models"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// 比如投一票加432分 86400/200 -> 需要200张赞成票才能给该帖子续一天
/*
  direction=1时,
      之前没有投过票，现在投了赞成票
      之前投了反对票，现在投了赞成票

  direction=0时，
      之前投了赞成票，现在取消投票
      之前投了返回票，现在取消投票

  direction=-1时,
      之前没有投过票，现在投反对票
      之前投了赞成票，现在投返回票

  限制：
      每个帖子发表之日起一个星期内允许用户投票，超过一个星期则不允许再投票
      到期之后将redis中的赞成票和反对票存入mysql
      到期之后删除redis中保存的key
*/
func PostVote(c *gin.Context, userID int64, p *models.VoteData) error {
	zap.L().Debug("postVote",
		zap.Int64("userID", userID),
		zap.String("postID", p.PostID),
		zap.Int8("direction", p.Direction))
	return redis.PostVote(
		c,
		strconv.Itoa(int(userID)),
		p.PostID,
		float64(p.Direction))
}
