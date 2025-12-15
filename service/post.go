package service

import (
	"blog_backend/api/model"
	"blog_backend/pkg/gormx"
	baseModel "blog_backend/pkg/model"
	"blog_backend/schema"
	"errors"
	"fmt"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

type PostService interface {
	CreatePost(request model.CreatePostRequest, userId uint) (*schema.Post, error)
	QueryPageList(pager *baseModel.Pager) (*baseModel.PageResponse, error)
	QueryPostById(postId uint) (*model.PostInfo, error)
	UpdatePost(request model.UpdatePostRequest, userId uint) (*schema.Post, error)
	DeletePost(postId uint, userId uint) error
}

type PostServiceImpl struct {
	DB *gorm.DB
}

func NewPostService() *PostServiceImpl {
	return &PostServiceImpl{
		DB: gormx.DB,
	}
}

// 新增文章
func (service *PostServiceImpl) CreatePost(request model.CreatePostRequest, userId uint) (*schema.Post, error) {
	post := schema.Post{
		Title:   request.Title,
		Content: request.Content,
		UserId:  userId,
	}
	if err := service.DB.Create(&post).Error; err != nil {
		return nil, errors.New("新增文章失败")
	}
	return &post, nil
}

func (service *PostServiceImpl) QueryPageList(pager *baseModel.Pager) (*baseModel.PageResponse, error) {
	db := service.DB
	var count int64
	if err := db.Model(&schema.Post{}).Count(&count).Error; err != nil {
		zap.L().Error("查询文章条数失败，失败原因：%v" + err.Error())
		return nil, errors.New("查询文章失败")
	}

	offset := pager.GetOffset()
	limit := pager.GetLimit()
	if pager.SortBy != "" {
		db.Order(pager.SortBy + " " + pager.SortOrder)
	}
	var posts []schema.Post
	if err := db.Offset(offset).Limit(limit).Find(&posts).Error; err != nil {
		return nil, err
	}
	reulst := &baseModel.PageResponse{
		Total: count,
		Data:  posts,
	}
	return reulst, nil
}

func (service *PostServiceImpl) QueryPostById(postId uint) (*model.PostInfo, error) {
	var post schema.Post
	if err := service.DB.First(&post, postId).Error; err != nil {
		zap.L().Info(fmt.Sprintf("查询文章【%d】失败, 失败原因：%v", postId, err))
		return nil, errors.New("查询文章详情失败")
	}
	var user schema.User
	if err := service.DB.First(&user, post.UserId).Error; err != nil {
		return nil, errors.New("查询文章作者失败")
	}
	return &model.PostInfo{
		ID:        postId,
		Title:     post.Title,
		Content:   post.Content,
		CreatedAt: post.CreatedAt,
		UpdatedAt: post.UpdatedAt,
		Author:    user.Username,
	}, nil
}

func (service *PostServiceImpl) UpdatePost(request model.UpdatePostRequest, userId uint) (*schema.Post, error) {
	db := service.DB
	var post schema.Post
	if err := db.First(&post, request.PostId).Error; err != nil {
		return nil, errors.New("没有查询到文章")
	}
	if post.UserId != userId {
		return nil, errors.New("你没有当前文章的修改权限")
	}
	if err := service.DB.Model(&post).
		Update("title", request.Title).
		Update("content", request.Content).Error; err != nil {
		return nil, errors.New("修改文章失败")
	}
	return &post, nil
}

func (service *PostServiceImpl) DeletePost(postId uint, userId uint) error {
	db := service.DB
	var post schema.Post
	if err := db.First(&post, postId).Error; err != nil {
		return errors.New("没有查询到文章")
	}
	if post.UserId != userId {
		return errors.New("你没有当前文章的删除权限")
	}
	if err := db.Delete(&post, postId).Error; err != nil {
		return errors.New("删除文章失败")
	}
	return nil
}
