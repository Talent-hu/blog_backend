package config

import (
	"errors"
	"flag"
	"fmt"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

var Conf = new(Config)

const DEFAULT_CONFIG_FILE = "./config.yaml"

// 初始化配置文件
func InitConfig() error {
	var config string
	flag.StringVar(&config, "e", "", "please choose conf file")
	flag.Parse()
	if config == "" {
		config = DEFAULT_CONFIG_FILE
		fmt.Println("加载项目默认配置")
	} else {
		fmt.Println("加载指定配置文件")
	}
	v := viper.New()
	//v.SetConfigType("yaml")
	v.SetConfigFile(config)
	if err := v.ReadInConfig(); err != nil {
		return errors.New("解析配置文件失败！")
	}
	if err := v.Unmarshal(&Conf); err != nil {
		fmt.Printf("配置文件解析失败，%v", err)
		panic(err)
	}

	// 配置文件监听
	v.WatchConfig()
	v.OnConfigChange(func(in fsnotify.Event) {
		if err := v.Unmarshal(&Conf); err != nil {
			fmt.Printf("配置文件解析失败，%v", err)
			panic(err)
		}
	})
	return nil
}
