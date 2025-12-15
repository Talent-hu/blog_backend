package router

import (
	"blog_backend/api"
	"blog_backend/middleware"

	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/gin-gonic/gin"
	"github.com/swaggo/files"
)

func RegisterRoute(r *gin.Engine) {
	public := r.Group("/api")
	public.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	authRouter := public.Group("/auth")
	authApi := api.NewAuthApi()
	{
		// 密码登录
		authRouter.POST("/login", authApi.Login)
		authRouter.POST("/register", authApi.Register)
	}

	// 受保护路由
	protected := r.Group("/api")
	protected.Use(middleware.Auth())
	postRouter := protected.Group("/post")
	postApi := api.NewPostApi()
	{
		postRouter.POST("/add", postApi.Create)
		postRouter.GET("/pageQuery", postApi.QueryPageList)
		postRouter.GET("/queryById", postApi.QueryPostById)
		postRouter.POST("/update", postApi.UpdatedPost)
		postRouter.DELETE("/:postId", postApi.DeletePost)
	}
	commentRouter := protected.Group("/comment")
	commentApi := api.NewCommentApi()
	{
		commentRouter.POST("/add", commentApi.CreateComment)
		commentRouter.GET("/pageQuery", commentApi.PageQueryList)
	}
}
