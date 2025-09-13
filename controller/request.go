package controller

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"
)

const CtxtUserIdKey = "UserID"

var ErrorUserNotLogin = errors.New("用户未登录")

func getCurrentUser(c *gin.Context) (UserID int64, err error) {
	uid, ok := c.Get(CtxtUserIdKey)
	if !ok {
		err = ErrorUserNotLogin
		return
	}
	UserID, ok = uid.(int64)
	if !ok {
		err = ErrorUserNotLogin
		return
	}
	return
}

func getPageInfo(c *gin.Context) (int64, int64) {
	// 获取分页参数
	pageNoStr := c.Query("pageNo")
	pageSizeStr := c.Query("pageSize")
	var (
		pageNo   int64
		pageSize int64
		err      error
	)
	pageNo, err = strconv.ParseInt(pageNoStr, 10, 64)
	if err != nil {
		pageNo = 1
	}
	pageSize, err = strconv.ParseInt(pageSizeStr, 10, 64)
	if err != nil {
		pageSize = 10
	}

	return pageNo, pageSize
}
