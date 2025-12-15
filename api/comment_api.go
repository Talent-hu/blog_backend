package api

import (
	"blog_backend/api/model"
	"blog_backend/pkg/ginx"
	"blog_backend/service"

	"github.com/gin-gonic/gin"
)

type CommentApi struct {
	commentService service.CommentService
}

func NewCommentApi() *CommentApi {
	return &CommentApi{
		commentService: service.NewCommentService(),
	}
}

// CreateComment 创建评论
// @Summary      创建评论
// @Description  创建评论
// @Tags         评论管理
// @Accept       json
// @Produce      json
// @Param        data    body  model.CreateCommentRequest  true "新增评论请求"
// @Param        Authorization   header      string  true    "Authentication header"
// @Success      200  {object}  model.Result{data=schema.Comment}  ""
// @Failure      400  {object}  model.Result  "参数校验失败"
// @Router       /comment/add [post]
func (api *CommentApi) CreateComment(ctx *gin.Context) {
	var request model.CreateCommentRequest
	err := ginx.BindJsonAndValid(ctx, &request)
	if err != nil {
		ginx.ArgsFailed(ctx, err)
		return
	}
	userId := ctx.GetUint("user_id")
	comment, err := api.commentService.CreateComment(&request, userId)
	ginx.Result(ctx, comment, err)
}

// PageQueryList 查询文章下的所有评论
// @Summary      查询文章下的所有评论
// @Description  查询文章下的所有评论
// @Tags         评论管理
// @Accept       json
// @Produce      json
// @Param        pageNo    query  int  true "页码"
// @Param        pageSize  query  int  true "每页条数"
// @param        postId    query  uint true  "文章ID"
// @Param        sortBy    query  string  false "排序字段"
// @Param        sortOrder query  string false "string enums"  "排序方式" Enums(asc,desc,ASC,DESC)
// @Param        Authorization   header      string  true    "Authentication header"
// @Success      200  {object}  model.Result{data=model.PageResponse}  "返回评论列表"
// @Failure      400  {object}  model.Result  "参数校验失败"
// @Router       /comment/pageQuery [get]
func (api *CommentApi) PageQueryList(ctx *gin.Context) {
	var request model.QueryCommentListRequest
	err := ginx.BindQuery(ctx, &request)
	if err != nil {
		ginx.ArgsFailed(ctx, err)
		return
	}
	list, err := api.commentService.PageQueryList(&request)
	ginx.Result(ctx, list, err)
}
