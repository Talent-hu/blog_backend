package gormx

import (
	"blog_backend/config"
	"errors"

	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func New() error {
	database := config.Conf.DataBaseConfig
	if database == nil || database.DbName == "" {
		zap.L().Error("为找到数据连接配置")
		return errors.New("为找到数据连接配置")
	}
	db, err := gorm.Open(mysql.New(mysql.Config{
		DSN:                       database.DNS(),
		DefaultStringSize:         256,
		DisableDatetimePrecision:  true,
		DontSupportRenameIndex:    true,
		DontSupportRenameColumn:   true,
		SkipInitializeWithVersion: false,
	}), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		zap.L().DPanic("连接mysql失败！err:" + err.Error())
		return errors.New("连接数据库失败")
	}
	sqlDb, _ := db.DB()
	sqlDb.SetMaxOpenConns(database.MaxOpenConns)
	sqlDb.SetMaxIdleConns(database.MaxIdleConns)
	DB = db
	return nil
}
