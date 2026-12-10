package config

import (
	"strings"

	"gorm.io/gorm/logger"
)

type GeneralDB struct {
	Prefix          string `mapstructure:"prefix" json:"prefix" yaml:"prefix"`
	Dbname          string `mapstructure:"db-name" json:"db-name" yaml:"db-name"`
	Path            string `mapstructure:"path" json:"path" yaml:"path"`
	LogMode         string `mapstructure:"log-mode" json:"log-mode" yaml:"log-mode"`
	MaxIdleConns    int    `mapstructure:"max-idle-conns" json:"max-idle-conns" yaml:"max-idle-conns"`
	MaxOpenConns    int    `mapstructure:"max-open-conns" json:"max-open-conns" yaml:"max-open-conns"`
	ConnMaxLifetime int    `mapstructure:"conn-max-lifetime" json:"conn-max-lifetime" yaml:"conn-max-lifetime"`
	Singular        bool   `mapstructure:"singular" json:"singular" yaml:"singular"`
	LogZap          bool   `mapstructure:"log-zap" json:"log-zap" yaml:"log-zap"`
}

func (c GeneralDB) LogLevel() logger.LogLevel {
	switch strings.ToLower(c.LogMode) {
	case "silent":
		return logger.Silent
	case "error":
		return logger.Error
	case "warn":
		return logger.Warn
	case "info":
		return logger.Info
	default:
		return logger.Info
	}
}
