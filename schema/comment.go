package schema

import (
	"blog_backend/pkg/model"
)

type Comment struct {
	model.Model
	Content string `gorm:"type:varchar(200);comment:评论内容" json:"content"`
	UserId  uint   `gorm:"type:bigint;comment:评论者ID" json:"userId"`
	PostId  uint   `gorm:"type:bigint;comment:文章ID" json:"postId"`
	User    User   `json:"-"`
	Post    Post   `json:"-"`
}

func (c *Comment) TableName() string {
	return "comments"
}
