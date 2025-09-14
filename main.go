package main

import (
	"context"
	"fmt"
	"gin-demo/controller"
	"gin-demo/dao/mysql"
	"gin-demo/dao/redis"
	"gin-demo/logger"
	"gin-demo/models"
	"gin-demo/pkg/snowflake"
	"gin-demo/routes"
	"gin-demo/settings"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
)

// @title gin_webapp接口文档
// @version 0.1.0
// @description gin webapp接口文档
// @termsOfService

// @contact.name API Support
// @contact.url
// @contact.email labike12345@gmail.com

// @license.name Apache 2.0
// @license.url

// @host http://localhost:8081
// @BasePath http://localhost:8081/api/v1/xxx

func main() {
	// 1. 加载配置
	//if len(os.Args) < 2 {
	//	fmt.Printf("need config file path\n")
	//	return
	//}
	//if err := settings.Init(os.Args[1]); err != nil {
	//	fmt.Printf("配置文件初始化失败, err:%v\n", err)
	//	return
	//}
	if err := settings.Init(); err != nil {
		fmt.Printf("配置文件初始化失败, err:%v\n", err)
		return
	}

	// 2. 初始化日志
	if err := logger.Init(settings.Conf.LogConfig, settings.Conf.Mode); err != nil {
		fmt.Printf("日志初始化失败, err:%v\n", err)
		return
	}
	defer zap.L().Sync()
	zap.L().Debug("logger init success...")

	// 3. 初始化mysql配置连接
	if err := mysql.Init(settings.Conf.MySQLConfig); err != nil {
		fmt.Printf("mysql初始化失败, err:%v\n", err)
		return
	}
	defer mysql.Close()

	// 4. 初始化redis连接
	if err := redis.Init(settings.Conf.RedisConfig); err != nil {
		fmt.Printf("redis初始化失败, err:%v\n", err)
		return
	}
	defer redis.Close()

	// 初始化用户id
	if err := snowflake.Init(settings.Conf.StartTime, settings.Conf.MachineID); err != nil {
		fmt.Printf("init snowflake err:%v\n", err)
		return
	}

	// 初始化翻译器
	if err := controller.InitTrans("zh"); err != nil {
		fmt.Printf("init translator err:%v\n", err)
		return
	}

	// 5. 注册路由
	r := routes.SetUpRouter(settings.Conf.Mode)
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", settings.Conf.Port),
		Handler: r,
	}

	go func() {
		// 开启一个goroutine启动服务
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	// 等待中断信号来优雅地关闭服务器，为关闭服务器操作设置一个5秒的超时
	quit := make(chan os.Signal, 1) // 创建一个接收信号的通道
	// kill 默认会发送 syscall.SIGTERM 信号
	// kill -2 发送 syscall.SIGINT 信号，我们常用的Ctrl+C就是触发系统SIGINT信号
	// kill -9 发送 syscall.SIGKILL 信号，但是不能被捕获，所以不需要添加它
	// signal.Notify把收到的 syscall.SIGINT或syscall.SIGTERM 信号转发给quit
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM) // 此处不会阻塞
	<-quit                                               // 阻塞在此，当接收到上述两种信号时才会往下执行
	zap.L().Info("Shutdown Server ...")
	// 创建一个5秒超时的context
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	// 5秒内优雅关闭服务（将未处理完的请求处理完再关闭服务），超过5秒就超时退出
	if err := srv.Shutdown(ctx); err != nil {
		zap.L().Fatal("Server Shutdown: ", zap.Error(err))
	}

	zap.L().Info("Server exiting")
	// 6. 启动服务
}

func SignUpParamStructLevelValidation(sl validator.StructLevel) {
	su := sl.Current().Interface().(models.ParamSignUp)

	if su.Password != su.RePassword {
		sl.ReportError(su.RePassword, "re_password", "RePassword", "eqfield", "password")
	}
}
