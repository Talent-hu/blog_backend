package middleware

import (
	"blog_backend/pkg/jwt"
	"blog_backend/pkg/model"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func Auth() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// 从请求头获取token
		authHeader := ctx.GetHeader("Authorization")
		if authHeader == "" {
			ctx.JSON(http.StatusUnauthorized, model.FailedNotToken("未提供认证令牌"))
			ctx.Abort()
			return
		}

		// 检查 Bearer token 格式
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			ctx.JSON(http.StatusUnauthorized, model.FailedNotToken("认证令牌格式错误"))
			ctx.Abort()
			return
		}

		// 验证 token
		userId, err := jwt.ExtractTokenID(ctx)
		if err != nil {
			ctx.JSON(http.StatusUnauthorized, model.FailedNotToken("无效的认证令牌"))
			ctx.Abort()
			return
		}
		ctx.Set("user_id", userId)

		ctx.Next()
	}
}
