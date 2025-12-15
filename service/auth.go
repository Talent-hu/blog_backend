package service

import (
	"blog_backend/api/model"
	"blog_backend/pkg/gormx"
	"blog_backend/pkg/jwt"
	"blog_backend/schema"
	"errors"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService interface {
	Login(request model.LoginRequest) (*model.LoginResponse, error)
	Register(request model.RegisterRequest) error
}

type AuthServiceImpl struct {
	DB *gorm.DB
}

func NewAuthService() *AuthServiceImpl {
	return &AuthServiceImpl{
		DB: gormx.DB,
	}
}

func (service *AuthServiceImpl) Login(request model.LoginRequest) (*model.LoginResponse, error) {
	var user schema.User
	if err := service.DB.Where("username=?", request.Username).First(&user).Error; err != nil {
		return nil, errors.New("用户或密码不正确")
	}
	// 比较密码
	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(request.Password))
	if err != nil {
		return nil, errors.New("用户或密码不正确")
	}

	token, err := jwt.GenerateToken(user.ID)
	if err != nil {
		return nil, err
	}
	return &model.LoginResponse{
		Token: token,
	}, nil
}

func (service *AuthServiceImpl) Register(request model.RegisterRequest) error {
	user := schema.User{
		Username: request.Username,
		Password: request.Password,
		Email:    request.Email,
		Age:      request.Age,
		Gender:   request.Gender,
		Mobile:   request.Mobile,
	}
	if err := service.DB.Create(&user).Error; err != nil {
		return errors.New("注册用户失败")
	}
	return nil
}
