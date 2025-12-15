package model

import (
	"blog_backend/pkg/validatorx"
)

type LoginRequest struct {
	Username string `json:"username" binding:"required"` // 用户名
	Password string `json:"password" binding:"required"` // 密码
}

func (login LoginRequest) GetMessage() validatorx.ValidatorMessages {
	return validatorx.ValidatorMessages{
		"username.required": "账号不能为空",
		"password.required": "密码不能为空",
	}
}

type LoginResponse struct {
	Token string `json:"token"` // token值
}

type RegisterRequest struct {
	Username string `json:"username" validate:"required"`    // 用户名
	Password string `json:"password" validate:"required"`    // 密码
	Email    string `json:"email" validate:"required,email"` // 邮箱
	Age      uint8  `json:"age" `                            // 年龄
	Gender   uint8  `json:"gender"`                          // 性别
	Mobile   string `json:"mobile"`                          // 电话号码
}
