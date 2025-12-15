package model

import (
	"blog_backend/pkg/model"
	"blog_backend/pkg/validatorx"
)

type CreatePostRequest struct {
	Title   string `json:"title" binding:"required"`   // 文章标题
	Content string `json:"content" binding:"required"` // 文章内容
}

func (login *CreatePostRequest) GetMessage() validatorx.ValidatorMessages {
	return validatorx.ValidatorMessages{
		"title.required":   "文章标题不能为空",
		"content.required": "文章内容不能为空",
	}
}

type PostInfo struct {
	ID        uint            `json:"id"`        // 文章ID
	UserId    uint            `json:"userId"`    // 作者ID
	Author    string          `json:"author"`    // 作者名称
	Title     string          `json:"title"`     // 文章标题
	Content   string          `json:"content"`   // 文章内容
	CreatedAt model.LocalTime `json:"createdAt"` // 创建时间
	UpdatedAt model.LocalTime `json:"updatedAt"` // 修改时间
}

// UpdatePostRequest 更新文章请求体
type UpdatePostRequest struct {
	PostId  uint   `json:"postId" binding:"required"`  // 文章ID
	Title   string `json:"title"  binding:"required"`  // 文章标题
	Content string `json:"content" binding:"required"` // 文章内容
}

func (u UpdatePostRequest) GetMessage() validatorx.ValidatorMessages {
	return validatorx.ValidatorMessages{
		"postId.required":  "文章ID不能为空",
		"title.required":   "文章标题不能为空",
		"content.required": "文章内容不能为空",
	}
}
