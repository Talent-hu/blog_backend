package api

import (
	"blog_backend/api/model"
	"blog_backend/pkg/ginx"
	baseModel "blog_backend/pkg/model"
	"blog_backend/service"

	"github.com/gin-gonic/gin"
	"github.com/spf13/cast"
)

type PostApi struct {
	postService service.PostService
}

func NewPostApi() *PostApi {
	return &PostApi{
		postService: service.NewPostService(),
	}
}

// Create @Summary  新增文章
// @Description  用户新增文章
// @Tags         文章管理
// @Accept       json
// @Produce      json
// @Param        Authorization   header      string  true    "Authentication header"
// @Param        request body   model.CreatePostRequest true "新增文章请求体"
// @Success      200  {object}  model.Result{data=schema.Post}  "成功返回创建的用户信息"
// @Failure      400  {object}  model.Result  "参数校验失败"
// @Router       /post/add [post]
func (api *PostApi) Create(ctx *gin.Context) {
	var request model.CreatePostRequest
	err := ginx.BindJsonAndValid(ctx, &request)
	if err != nil {
		ginx.ArgsFailed(ctx, err)
		return
	}
	userId := ctx.GetUint("user_id")
	post, err := api.postService.CreatePost(request, userId)
	ginx.Result(ctx, post, err)
}

// QueryPageList 分页查询文章
// @Summary      分页查询文章
// @Description  分页查询文章
// @Tags         文章管理
// @Accept       json
// @Produce      json
// @Param        pageNo    query  int  true "页码"
// @Param        pageSize  query  int  true "每页条数"
// @Param        sortBy    query  string  false "排序字段"
// @Param        sortOrder query  string false "string enums"  "排序方式" Enums(asc,desc,ASC,DESC)
// @Param        Authorization   header      string  true    "Authentication header"
// @Success      200  {object}  model.Result{data=model.PageResponse}  "成功返回创建的用户信息"
// @Failure      400  {object}  model.Result  "参数校验失败"
// @Router       /post/pageQuery [get]
func (api *PostApi) QueryPageList(ctx *gin.Context) {
	var pager baseModel.Pager
	err := ginx.BindQuery(ctx, &pager)
	if err != nil {
		ginx.ArgsFailed(ctx, err)
		return
	}
	list, err := api.postService.QueryPageList(&pager)
	ginx.Result(ctx, list, err)
}

// QueryPostById 查询文章详情
// @Summary      查询文章详情
// @Description  查询文章详情
// @Tags         文章管理
// @Accept       json
// @Produce      json
// @Param        postId    query  uint  true "文章ID"
// @Param        Authorization   header      string  true    "Authentication header"
// @Success      200  {object}  model.Result{data=model.PostInfo}  "成功返回文章信息"
// @Failure      400  {object}  model.Result  "参数校验失败"
// @Router       /post/queryById [get]
func (api *PostApi) QueryPostById(ctx *gin.Context) {
	postId, err := ginx.BindQueryUint(ctx, "postId")
	if err != nil {
		ginx.FailRes(ctx, err)
		return
	}
	postInfo, err := api.postService.QueryPostById(postId)
	ginx.Result(ctx, postInfo, err)
}

// UpdatedPost   修改文章
// @Summary      修改文章
// @Description  修改文章
// @Tags         文章管理
// @Accept       json
// @Produce      json
// @Param        data     body  model.UpdatePostRequest  true "修改文章请求"
// @Param        Authorization   header      string  true    "Authentication header"
// @Success      200  {object}  model.Result{data=schema.Post}  ""
// @Failure      400  {object}  model.Result  "参数校验失败"
// @Router       /post/update [post]
func (api *PostApi) UpdatedPost(ctx *gin.Context) {
	var request model.UpdatePostRequest
	err := ginx.BindJsonAndValid(ctx, &request)
	if err != nil {
		ginx.ArgsFailed(ctx, err)
		return
	}
	userId := ctx.GetUint("user_id")
	post, err := api.postService.UpdatePost(request, userId)
	ginx.Result(ctx, post, err)
}

// DeletePost    删除文章
// @Summary      删除文章
// @Description  删除文章
// @Tags         文章管理
// @Accept       json
// @Produce      json
// @Param        postId     path  uint  true "文章ID"
// @Param        Authorization   header      string  true    "Authentication header"
// @Success      200  {object}  model.Result{data=nil}  ""
// @Failure      400  {object}  model.Result  "参数校验失败"
// @Router       /post/{postId} [delete]
func (api *PostApi) DeletePost(ctx *gin.Context) {
	postIdStr := ctx.Param("postId")
	postId := cast.ToUint(postIdStr)
	userId := ctx.GetUint("user_id")
	err := api.postService.DeletePost(postId, userId)
	ginx.Result(ctx, nil, err)
}
