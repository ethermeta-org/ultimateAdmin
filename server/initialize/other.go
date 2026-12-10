package initialize

import (
	"fmt"

	"github.com/ethermeta-org/ultimateAdmin/server/global"
	"github.com/ethermeta-org/ultimateAdmin/server/utils"
)

func OtherInit() error {
	dr, err := utils.ParseDuration(global.GVA_CONFIG.JWT.ExpiresTime)
	if err != nil {
		return fmt.Errorf("parse jwt expires_time: %w", err)
	}
	if _, err = utils.ParseDuration(global.GVA_CONFIG.JWT.BufferTime); err != nil {
		return fmt.Errorf("parse jwt buffer_time: %w", err)
	}
	if global.BlackCache != nil {
		global.BlackCache.Stop()
	}
	global.BlackCache = global.NewTTLCache(dr, global.DefaultCacheCleanupInterval)
	return nil
}
