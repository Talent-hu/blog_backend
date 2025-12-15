package config

import (
	"fmt"
	"time"
)

type Config struct {
	*ServerConfig   `mapstructure:"server" yaml:"server"`
	*DataBaseConfig `mapstructure:"database" yaml:"database"`
	*LogConfig      `mapstructure:"log" yaml:"log"`
	*JwtConfig      `mapstructure:"jwt" yaml:"jwt"`
}

type ServerConfig struct {
	Name     string `mapstructure:"name" yaml:"name"`
	IP       string `mapstructure:"ip" yaml:"ip"`
	HttpPort int    `mapstructure:"port" yaml:"port"`
	Version  string `mapstructure:"version" yaml:"version"`
	Mode     string `mapstructure:"mode" yaml:"mode"`
}

type DataBaseConfig struct {
	Host         string `mapstructure:"host" yaml:"host"`
	Port         int    `mapstructure:"port" yaml:"port"`
	Username     string `mapstructure:"username" yaml:"username"`
	Password     string `mapstructure:"password" yaml:"password"`
	DbName       string `mapstructure:"dbName" yaml:"dbName"`
	Config       string `mapstructure:"config" yaml:"config"`
	MaxIdleConns int    `mapstructure:"maxIdleConns" yaml:"maxIdleConns"`
	MaxOpenConns int    `mapstructure:"maxOpenConns" yaml:"maxOpenConns"`
}

func (m *DataBaseConfig) DNS() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?%s&charset=utf8mb4&parseTime=true&loc=Local",
		m.Username, m.Password, m.Host, m.Port, m.DbName, m.Config)
}

type LogConfig struct {
	Level      string `mapstructure:"level" yaml:"level"`
	FileName   string `mapstructure:"fileName" yaml:"fileName"`
	MaxSize    int    `mapstructure:"maxSize" yaml:"maxSize"`
	MaxAge     int    `mapstructure:"maxAge" yaml:"maxAge"`
	MaxBackups int    `mapstructure:"maxBackups" yaml:"maxBackups"`
}

type JwtConfig struct {
	SecretKey       string        `mapstructure:"secret_key"`
	ExpirationHours time.Duration `mapstructure:"expiration_hours" yaml:"expiration_hours"`
	Issuer          string        `mapstructure:"issuer" yaml:"issuer"`
}
