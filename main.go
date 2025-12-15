package main

import (
	"blog_backend/config"
	_ "blog_backend/docs"
	"blog_backend/middleware"
	"blog_backend/pkg/gormx"
	"blog_backend/pkg/loggerx"
	"blog_backend/pkg/validatorx"
	"blog_backend/router"
	"fmt"

	"github.com/gin-gonic/gin"
)

// @title           Blog系统
// @version         1.0.0
// @description     这是一个使用 Gin 和 Swagger 的项目。
// @termsOfService  http://swagger.io/terms/
// @contact.name    API 支持
// @contact.url     http://www.example.com/support
// @contact.email   support@example.com
// @license.name    Apache 2.0
// @license.url     http://www.apache.org/licenses/LICENSE-2.0.html
// @host            localhost:8090
// @BasePath        /api
// @schemes         http https
func main() {
	// 初始化配置
	err := config.InitConfig()
	if err != nil {
		panic(err)
	}

	// 加载日志组件
	err = loggerx.Init(config.Conf.LogConfig, config.Conf.Mode)
	if err != nil {
		panic("日志组件加载失败" + err.Error())
	}

	// 简历数据库连接
	err = gormx.New()
	if err != nil {
		panic(err)
	}

	// 数据迁移
	//_ = gormx.DB.AutoMigrate(
	//	&schema.User{},
	//	&schema.Post{},
	//	&schema.Comment{},
	//)

	// 初始化自定义验证器
	validatorx.InitializeValidator()

	gin.SetMode(gin.DebugMode)
	engine := gin.New()
	// 配置中间件
	engine.Use(
		middleware.GinLogger(),
		middleware.GinRecovery(true),
		middleware.Cors(),
	)

	// 注册路由
	router.RegisterRoute(engine)

	address := fmt.Sprintf("%s:%d", config.Conf.IP, config.Conf.HttpPort)
	err = engine.Run(address)
	if err != nil {
		fmt.Println("服务启动失败")
	}

}
