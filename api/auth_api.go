package api

import (
	"blog_backend/api/model"
	"blog_backend/pkg/ginx"
	"blog_backend/service"

	"github.com/gin-gonic/gin"
)

type AuthApi struct {
	authService service.AuthService
}

func NewAuthApi() *AuthApi {
	return &AuthApi{
		authService: service.NewAuthService(),
	}
}

// Login @Summary      用户登录
// @Description  使用用户名和密码进行登录
// @Tags         用户管理
// @Accept       json
// @Produce      json
// @Param        request body   model.LoginRequest true "登录请求体"
// @Success      200  {object}  model.Result{data=model.LoginResponse}  "成功登录请求体"
// @Failure      400  {object}  model.Result  "参数校验失败"
// @Router       /auth/login [post]
func (api *AuthApi) Login(ctx *gin.Context) {
	var request model.LoginRequest
	err := ginx.BindJsonAndValid(ctx, &request)
	if err != nil {
		ginx.ArgsFailed(ctx, err)
		return
	}
	login, err := api.authService.Login(request)
	ginx.Result(ctx, login, err)
}

// Register @Summary      用户注册
// @Description  使用邮箱和用户名进行新用户注册
// @Tags         用户管理
// @Accept       json
// @Produce      json
// @Param        request body   model.RegisterRequest true "注册请求体"
// @Success      200  {object}  model.Result{data=nil}  "成功返回创建的用户信息"
// @Failure      400  {object}  model.Result  "参数校验失败"
// @Router       /auth/register [post]
func (api *AuthApi) Register(ctx *gin.Context) {
	var request model.RegisterRequest
	err := ginx.BindJsonAndValid(ctx, &request)
	if err != nil {
		ginx.ArgsFailed(ctx, err)
		return
	}
	err = api.authService.Register(request)
	ginx.Result(ctx, nil, err)

}
