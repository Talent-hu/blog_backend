
# 博客系统

## 项目简介
该系统是一个博客系统后端项目。项目包含用户的登录，注册，发布博客文章、查询文章、修改文章、删除文章、该文章发布评论，查询文章评论等功能

## 技术说明
 - web框架： gin
 - orm框架： gorm
 - 数据库： mysql
 - 配置加载： viper
 - 日志框架： zap
 - 参数验证： go-playground
 - 登录权限控制： jwt
 

## 安装步骤

`先执行下面命令拉取依赖包`
```shell
 go mod tidy
 ```
`数据库建表说明`
```txt
方式一：将项目根目录下blog.sql中的sql建表语句导入mysql中,

方式二：数据迁移
打开main.go文件，将数据迁移的注释打开，启动项目，即可完成数据库建表
```

 
 `启动项目`
```shell
 go run main.go
```
---
执行启动命令，在控制台没有报错，表示启动成功，请求http://127.0.0.1:8090/swagger/index.html可以访问项目swagger接口文档

## 项目目录
---
```
blog_backend
├─ api
│  ├─ auth_api.go
│  ├─ comment_api.go
│  ├─ model
│  │  ├─ auth_model.go
│  │  ├─ comment_model.go
│  │  └─ post_model.go
│  └─ post_api.go
├─ blog.sql
├─ config
│  ├─ config.go
│  └─ viper.go
├─ config.yaml
├─ docs
│  ├─ docs.go
│  ├─ swagger.json
│  └─ swagger.yaml
├─ go.mod
├─ go.sum
├─ main.go
├─ mall_log.log
├─ middleware
│  ├─ auth.go
│  ├─ cors.go
│  └─ logger.go
├─ pkg
│  ├─ bizerr
│  │  └─ biz_error.go
│  ├─ ginx
│  │  └─ ginx.go
│  ├─ gormx
│  │  └─ gorm.go
│  ├─ jwt
│  │  └─ token.go
│  ├─ loggerx
│  │  └─ logger.go
│  ├─ model
│  │  ├─ pagination.go
│  │  └─ result.go
│  ├─ utils
│  │  └─ util.go
│  └─ validatorx
│     └─ validator.go
├─ README.md
├─ router
│  └─ router.go
├─ schema
│  ├─ comment.go
│  ├─ post.go
│  └─ user.go
├─ service
│  ├─ auth.go
│  ├─ comment.go
│  └─ post.go
└─ 作业要求.md

```
---