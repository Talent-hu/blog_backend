package model

import (
	baseModel "blog_backend/pkg/model"
	"blog_backend/pkg/validatorx"
)

type CreateCommentRequest struct {
	Content string `json:"content" binding:"required"` // 评论内容
	PostId  uint   `json:"postId" binding:"required"`  // 文章ID
}

func (request *CreateCommentRequest) GetMessage() validatorx.ValidatorMessages {
	return validatorx.ValidatorMessages{
		"content.required": "评论内容不能为空",
		"postId.required":  "文章ID不能为空",
	}
}

type QueryCommentListRequest struct {
	baseModel.Pager
	PostId uint `form:"postId" json:"postId" binding:"required"`
}

func (query *QueryCommentListRequest) GetMessage() validatorx.ValidatorMessages {
	return validatorx.ValidatorMessages{
		"postId.required": "文章ID不能为空",
	}
}

type CommentInfo struct {
	Content   string              `json:"content"`
	UserId    uint                `json:"userId"`
	Username  string              `json:"username"`
	PostId    uint                `json:"postId"`
	CreatedAt baseModel.LocalTime `json:"createdAt"`
}
