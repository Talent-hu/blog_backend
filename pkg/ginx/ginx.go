package ginx

import (
	"blog_backend/pkg/bizerr"
	"blog_backend/pkg/model"
	"blog_backend/pkg/validatorx"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func SuccessRes(g *gin.Context, data any) {
	g.JSON(http.StatusOK, model.Success(data))
}

func FailRes(g *gin.Context, err error) {
	g.JSON(http.StatusOK, model.Failed(err.Error()))
}

func ArgsFailed(g *gin.Context, err error) {
	g.JSON(http.StatusOK, bizerr.NewArgsErr(err.Error()))
}

func Result(g *gin.Context, data any, err error) {
	if err != nil {
		FailRes(g, err)
	} else {
		SuccessRes(g, data)
	}
}

func BindQuery(g *gin.Context, obj any) error {
	if err := g.ShouldBindQuery(obj); err != nil {
		errMsg := validatorx.GetErrorMsg(obj, err)
		return errors.New(errMsg)
	}
	return nil
}

// 绑定并校验请求参数
func BindJsonAndValid(g *gin.Context, data interface{}) error {
	if err := g.ShouldBindJSON(data); err != nil {
		errMsg := validatorx.GetErrorMsg(data, err)
		return errors.New(errMsg)
	}
	return nil
}

func BindGinPageContext(g *gin.Context) *model.Pager {
	var request *model.Pager
	if err := g.ShouldBindQuery(request); err != nil {
		request = model.NewPager()
	}
	return request
}

func BindQueryUint(ctx *gin.Context, paramName string) (uint, error) {
	uintValue := ctx.Query(paramName)
	if uintValue == "" {
		return 0, errors.New(fmt.Sprintf("%s不能为空", paramName))
	} else {
		parseUint, err := strconv.ParseUint(uintValue, 10, 0)
		if err != nil {
			return 0, errors.New(fmt.Sprintf("%s参数类型不正确", paramName))
		}
		return uint(parseUint), nil
	}
}
