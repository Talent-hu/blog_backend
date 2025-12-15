package schema

import (
	"blog_backend/pkg/model"
)

type Post struct {
	model.Model
	Title    string    `gorm:"type:varchar(50);not null;comment:标题" json:"title"`
	Content  string    `gorm:"type:varchar(2000);not null;comment:文章内容" json:"content"`
	UserId   uint      `gorm:"type:bigint;not null;comment:文章作者ID" json:"userId"`
	User     User      `json:"-"`
	Comments []Comment `json:"-"`
}

func (p *Post) TableName() string {
	return "posts"
}
