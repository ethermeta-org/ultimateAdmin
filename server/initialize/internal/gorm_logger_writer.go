package internal

import (
	"fmt"

	"github.com/ethermeta-org/ultimateAdmin/server/config"
	"github.com/ethermeta-org/ultimateAdmin/server/global"
	"gorm.io/gorm/logger"
)

type Writer struct {
	config config.GeneralDB
}

func NewWriter(config config.GeneralDB) *Writer {
	return &Writer{config: config}
}

func (c *Writer) Printf(message string, data ...any) {
	if !c.config.LogZap || global.GVA_LOG == nil {
		return
	}
	msg := fmt.Sprintf(message, data...)
	switch c.config.LogLevel() {
	case logger.Silent:
		global.GVA_LOG.Debug(msg)
	case logger.Error:
		global.GVA_LOG.Error(msg)
	case logger.Warn:
		global.GVA_LOG.Warn(msg)
	default:
		global.GVA_LOG.Info(msg)
	}
}
