package logic

import (
	"gin-demo/dao/mysql"
	"gin-demo/dao/redis"
	"gin-demo/models"
	"gin-demo/pkg/snowflake"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func CreatePost(c *gin.Context, p *models.Post) (err error) {
	// 生成post id
	p.ID = int64(snowflake.GenID())
	// 保存到数据库
	err = mysql.CreatePost(p)
	if err != nil {
		return err
	}
	err = redis.CreatePost(c, p.ID, p.CommunityID)
	if err != nil {
		return err
	}
	return nil
}

func GetPostById(pid int64) (data *models.ApiPostDetail, err error) {
	// 查询并组合其他数据
	post, err := mysql.GetPostById(pid)
	if err != nil {
		zap.L().Error("mysql.GetPostById(pid) failed",
			zap.Int64("pid", pid),
			zap.Error(err))
		return
	}
	// 根据帖子作者id查询作者信息
	user, err := mysql.GetUserById(post.AuthorID)
	if err != nil {
		zap.L().Error("mysql.GetUserById(pid) failed",
			zap.Int64("AuthorId", post.AuthorID),
			zap.Error(err))
		return
	}
	// 根据社区id查询社区详细信息
	community, err := mysql.GetCommunityDetailByID(post.CommunityID)
	if err != nil {
		zap.L().Error("mysql.GetCommunityDetailByID(communityId) failed",
			zap.Int64("communityId", post.CommunityID),
			zap.Error(err))
		return
	}
	data = &models.ApiPostDetail{
		Post:            post,
		AuthorName:      user.Username,
		CommunityDetail: community,
	}
	return
}

func GetPostList(pageNo, pageSize int64) (data []*models.ApiPostDetail, err error) {
	posts, err := mysql.GetPostList(pageNo, pageSize)
	if err != nil {
		return nil, err
	}
	data = make([]*models.ApiPostDetail, 0, len(data))
	for _, post := range posts {
		// 根据帖子作者id查询作者信息
		user, err := mysql.GetUserById(post.AuthorID)
		if err != nil {
			zap.L().Error("mysql.GetUserById(pid) failed",
				zap.Int64("AuthorId", post.AuthorID),
				zap.Error(err))
			continue
		}
		// 根据社区id查询社区详细信息
		community, err := mysql.GetCommunityDetailByID(post.CommunityID)
		if err != nil {
			zap.L().Error("mysql.GetCommunityDetailByID(communityId) failed",
				zap.Int64("communityId", post.CommunityID),
				zap.Error(err))
			continue
		}
		postDetail := &models.ApiPostDetail{
			Post:            post,
			AuthorName:      user.Username,
			CommunityDetail: community,
		}
		data = append(data, postDetail)
	}
	return
}

func GetPostList2(p *models.ParamPostList) (data []*models.ApiPostDetail, err error) {
	ids, err := redis.GetPostIDsInOrder(p)
	if err != nil {
		zap.L().Error("redis.GetPostIDsInOrder(p) failed")
		return
	}
	if len(ids) == 0 {
		zap.L().Error("redis.GetPostIDsInOrder(p) length 0")
		return
	}
	zap.L().Debug("redis.GetPostIDsInOrder(p)", zap.Any("length", ids))
	posts, err := mysql.GetPostListByScoreOrTime(ids)
	if err != nil {
		return
	}
	zap.L().Debug("redis.GetPostListByScoreOrTime(p)", zap.Any("posts", posts))
	// 提前查询每个帖子总的投票数
	voteData, err := redis.GetPostVoteData(ids)
	if err != nil {
		return
	}

	data = make([]*models.ApiPostDetail, 0, len(data))
	for idx, post := range posts {
		// 根据帖子作者id查询作者信息
		user, err := mysql.GetUserById(post.AuthorID)
		if err != nil {
			zap.L().Error("mysql.GetUserById(pid) failed",
				zap.Int64("AuthorId", post.AuthorID),
				zap.Error(err))
			continue
		}
		// 根据社区id查询社区详细信息
		community, err := mysql.GetCommunityDetailByID(post.CommunityID)
		if err != nil {
			zap.L().Error("mysql.GetCommunityDetailByID(communityId) failed",
				zap.Int64("communityId", post.CommunityID),
				zap.Error(err))
			continue
		}
		postDetail := &models.ApiPostDetail{
			Post:            post,
			VoteNum:         voteData[idx],
			AuthorName:      user.Username,
			CommunityDetail: community,
		}
		data = append(data, postDetail)
	}
	return
}

func GetPostListForCommunity(p *models.ParamPostList) (data []*models.ApiPostDetail, err error) {
	ids, err := redis.GetCommunityPostList(p)
	if err != nil {
		zap.L().Error("redis.GetPostIDsInOrder(p) failed")
		return
	}
	if len(ids) == 0 {
		zap.L().Error("redis.GetPostIDsInOrder(p) length 0")
		return
	}
	zap.L().Debug("redis.GetPostIDsInOrder(p)", zap.Any("length", ids))
	posts, err := mysql.GetPostListByScoreOrTime(ids)
	if err != nil {
		return
	}
	zap.L().Debug("redis.GetPostListByScoreOrTime(p)", zap.Any("posts", posts))
	// 提前查询每个帖子总的投票数
	voteData, err := redis.GetPostVoteData(ids)
	if err != nil {
		return
	}

	data = make([]*models.ApiPostDetail, 0, len(data))
	for idx, post := range posts {
		// 根据帖子作者id查询作者信息
		user, err := mysql.GetUserById(post.AuthorID)
		if err != nil {
			zap.L().Error("mysql.GetUserById(pid) failed",
				zap.Int64("AuthorId", post.AuthorID),
				zap.Error(err))
			continue
		}
		// 根据社区id查询社区详细信息
		community, err := mysql.GetCommunityDetailByID(post.CommunityID)
		if err != nil {
			zap.L().Error("mysql.GetCommunityDetailByID(communityId) failed",
				zap.Int64("communityId", post.CommunityID),
				zap.Error(err))
			continue
		}
		postDetail := &models.ApiPostDetail{
			Post:            post,
			VoteNum:         voteData[idx],
			AuthorName:      user.Username,
			CommunityDetail: community,
		}
		data = append(data, postDetail)
	}
	return
}

func GetPostListNew(p *models.ParamPostList) (data []*models.ApiPostDetail, err error) {
	if p.CommunityID == 0 {
		data, err = GetPostList2(p)
	} else {
		data, err = GetPostListForCommunity(p)
	}
	if err != nil {
		zap.L().Error("new GetPostList failed", zap.Error(err))
		return nil, err
	}
	return
}
