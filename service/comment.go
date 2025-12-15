package service

import (
	"blog_backend/api/model"
	"blog_backend/pkg/gormx"
	baseModel "blog_backend/pkg/model"
	"blog_backend/schema"
	"errors"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

type CommentService interface {
	CreateComment(request *model.CreateCommentRequest, userId uint) (*schema.Comment, error)
	PageQueryList(m *model.QueryCommentListRequest) (*baseModel.PageResponse, error)
}

type CommentServiceImpl struct {
	DB *gorm.DB
}

func NewCommentService() *CommentServiceImpl {
	return &CommentServiceImpl{
		DB: gormx.DB,
	}
}

func (service *CommentServiceImpl) CreateComment(request *model.CreateCommentRequest, userId uint) (*schema.Comment, error) {
	comment := schema.Comment{
		Content: request.Content,
		UserId:  userId,
		PostId:  request.PostId,
	}
	if err := service.DB.Create(&comment).Error; err != nil {
		return nil, errors.New("新增评论失败")
	}
	return &comment, nil
}

func (service *CommentServiceImpl) PageQueryList(request *model.QueryCommentListRequest) (*baseModel.PageResponse, error) {
	db := service.DB
	var count int64
	if err := db.Model(&schema.Comment{}).Count(&count).Error; err != nil {
		zap.L().Error("查询文章评论条数失败，失败原因：%v" + err.Error())
		return nil, errors.New("查询文章评论失败")
	}

	offset := request.GetOffset()
	limit := request.GetLimit()
	if request.SortBy != "" {
		db.Order(request.SortBy + " " + request.SortOrder)
	}
	var commentInfoList []model.CommentInfo
	if err := db.Table("comments").
		Select("comments.content, comments.user_id, comments.post_id,comments.created_at, users.username").
		Joins("join users on users.id = comments.user_id").
		Where("post_id=?", request.PostId).
		Offset(offset).
		Limit(limit).
		Scan(&commentInfoList).Error; err != nil {
		return nil, errors.New("查询文章评论失败")
	}
	return &baseModel.PageResponse{
		Total: count,
		Data:  commentInfoList,
	}, nil
}
