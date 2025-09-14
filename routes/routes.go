package routes

import (
	"gin-demo/controller"
	"gin-demo/logger"
	"gin-demo/middleware"
	"net/http"

	"github.com/gin-gonic/gin"
)

func SetUpRouter(mode string) *gin.Engine {
	if mode == gin.ReleaseMode {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(logger.GinLogger(), logger.GinRecovery(true))

	// 注册业务路由
	r.POST("/signup", controller.SignUpHandler)
	// 登录
	r.POST("/login", controller.Login)
	// 帖子列表
	v1 := r.Group("/api/v1")
	v1.Use(middleware.JWTAuthMiddleware())

	{
		v1.GET("/community", controller.CommunityHandler)
		v1.GET("/community/:id", controller.CommunityDetailHandler)

		v1.POST("/create", controller.CreatePostHandler)
		v1.GET("/post/:id", controller.GetPostDetailHandler)
		v1.GET("/posts", controller.GetPostListHandler)

		v1.POST("/vote", controller.VoteHandler)
		v1.GET("/posts2", controller.GetPostListHandler2)
	}

	//r.GET("/", func(c *gin.Context) {
	//	c.String(http.StatusOK, "hello gin")
	//})
	//
	//r.GET("/ping", middleware.JWTAuthMiddleware(), func(c *gin.Context) {
	//	c.String(http.StatusOK, "pong---")
	//})

	r.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"msg":  "not found",
			"code": http.StatusNotFound,
		})
	})

	return r
}
