package logic

import (
	"gin-demo/dao/mysql"
	"gin-demo/models"
	"gin-demo/pkg/snowflake"

	"go.uber.org/zap"
)

func CreatePost(p *models.Post) (err error) {
	// 生成post id
	p.ID = int64(snowflake.GenID())
	// 保存到数据库
	return mysql.CreatePost(p)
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
