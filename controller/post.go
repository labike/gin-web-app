package controller

import (
	"gin-demo/logic"
	"gin-demo/models"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func CreatePostHandler(c *gin.Context) {
	p := new(models.Post)
	// 获取请求参数
	if err := c.ShouldBindJSON(p); err != nil {
		zap.L().Error("create post failed", zap.Error(err))
		//zap.L().Debug("create post params", zap.Any("err", err))
		ResponseError(c, CodeInvalidParam)
		return
	}
	// 从context获取当前发帖用户id
	userID, err := getCurrentUser(c)
	if err != nil {
		ResponseError(c, CodeNeedLogin)
		return
	}
	p.AuthorID = userID
	// 创建帖子
	if err := logic.CreatePost(p); err != nil {
		zap.L().Error("logic.CreatePost failed", zap.Error(err))
		ResponseError(c, CodeServerBusy)
		return
	}
	// 返回响应
	ResponseSuccess(c, nil)
}

func GetPostDetailHandler(c *gin.Context) {
	// 获取请求参数 url帖子id
	pidStr := c.Param("id")
	pid, err := strconv.ParseInt(pidStr, 10, 64)
	if err != nil {
		zap.L().Error("get post detail invalid param", zap.Error(err))
		ResponseError(c, CodeInvalidParam)
	}
	// 根据id插查询数据
	data, err := logic.GetPostById(pid)
	if err != nil {
		zap.L().Error("logic.GetPostById failed", zap.Error(err))
		ResponseError(c, CodeServerBusy)
		return
	}
	ResponseSuccess(c, data)
}

// 分页获取帖子列表
func GetPostListHandler(c *gin.Context) {
	pageNo, pageSize := getPageInfo(c)
	data, err := logic.GetPostList(pageNo, pageSize)
	if err != nil {
		zap.L().Error("logic.GetPostList failed", zap.Error(err))
		ResponseError(c, CodeServerBusy)
		return
	}
	ResponseSuccess(c, data)
}
