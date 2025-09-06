package middleware

import (
	"gin-demo/controller"
	"gin-demo/pkg/jwt"
	"strings"

	"github.com/gin-gonic/gin"
)

func JWTAuthMiddleware() func(c *gin.Context) {
	return func(c *gin.Context) {
		authHeader := c.Request.Header.Get("Authorization")
		if authHeader == "" {
			//c.JSON(http.StatusOK, gin.H{
			//	"code": 2003,
			//	"msg":  "token不存在",
			//})
			controller.ResponseError(c, controller.CodeNeedLogin)
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			//c.JSON(http.StatusOK, gin.H{
			//	"code": 2004,
			//	"msg":  "token错误",
			//})
			controller.ResponseError(c, controller.CodeInvalidToken)
			c.Abort()
			return
		}

		mc, err := jwt.ParseToken(parts[1])
		if err != nil {
			//c.JSON(http.StatusOK, gin.H{
			//	"code": 2005,
			//	"msg":  "无效的token",
			//})
			controller.ResponseError(c, controller.CodeInvalidToken)
			c.Abort()
			return
		}
		c.Set(controller.CtxtUserIdKey, mc.UserID)
		c.Next()
	}
}
