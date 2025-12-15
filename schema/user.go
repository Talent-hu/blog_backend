package schema

import (
	"blog_backend/pkg/model"
	"errors"
	"html"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type User struct {
	model.Model
	Username string    `gorm:"type:varchar(30);index:idx_username,unique;not null;comment:账号" json:"username"`
	Password string    `gorm:"type:varchar(255);not null;comment:密码" json:"password"`
	Email    string    `gorm:"type:varchar(128);index:idx_email,unique;not null;comment:邮箱" json:"email"`
	Age      uint8     `gorm:"type:int;comment:年龄" json:"age"`
	Gender   uint8     `gorm:"type:tinyint;comment:性别" json:"gender"`
	Mobile   string    `gorm:"type:varchar(22);index:idx_mobile,unique;comment:电话号码" json:"mobile"`
	Posts    []Post    `gorm:"foreignKey:UserId"`
	Comments []Comment `gorm:"foreignKey:UserId"`
}

func (u *User) TableName() string {
	return "users"
}

// BeforeSave 保存密码前对密码进行加密,验证邮箱和电话号码是否唯一
func (u *User) BeforeSave(tx *gorm.DB) error {
	// 保存密码前对密码进行加密
	hasPassword, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.Password = string(hasPassword)
	u.Username = html.EscapeString(strings.TrimSpace(u.Username))

	// 验证邮箱
	var user User
	if u.Email != "" {
		if err := tx.Where("email=?", u.Email).Find(&user).Error; err != nil {
			return errors.New("邮箱已经被注册过，请勿重复注册")
		}
	}

	if u.Mobile != "" {
		if err := tx.Where("mobile=?", u.Mobile).Find(&user).Error; err != nil {
			return errors.New("电话号码已经被注册过，请勿重复注册")
		}
	}

	return nil
}
