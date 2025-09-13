package controller

import (
	"gin-demo/logic"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func CommunityHandler(c *gin.Context) {
	// 获取请求参数
	// 连接sql查询数据
	data, err := logic.GetCommunityList()
	if err != nil {
		zap.L().Error("logic.GetCommunityList failed", zap.Error(err))
		ResponseError(c, CodeServerBusy)
		return
	}
	// 返回响应
	ResponseSuccess(c, data)
}

func CommunityDetailHandler(c *gin.Context) {
	// 获取请求参数
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ResponseError(c, CodeInvalidParam)
		return
	}
	// 连接mysql获取详情
	data, err := logic.GetCommunityDetail(id)
	if err != nil {
		zap.L().Error("get community detail error", zap.Error(err))
		ResponseError(c, CodeServerBusy)
		return
	}
	// 返回详情
	ResponseSuccess(c, data)
}
