package controller

import (
	"errors"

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
