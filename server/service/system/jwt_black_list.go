package system

import (
	"fmt"
	"time"

	"github.com/ethermeta-org/ultimateAdmin/server/global"
	"github.com/ethermeta-org/ultimateAdmin/server/model/system"
	"github.com/ethermeta-org/ultimateAdmin/server/utils"
)

type JwtService struct{}

var JwtServiceApp = new(JwtService)

func (jwtService *JwtService) JsonInBlacklist(jwtList system.JwtBlacklist) (err error) {
	if err = global.GVA_DB.Create(&jwtList).Error; err != nil {
		return err
	}
	global.BlackCache.SetDefault(jwtList.Jwt, struct{}{})
	return nil
}

// LoadAll prunes expired blacklist entries on startup and reloads active revoked tokens into cache.
func LoadAll() error {
	if global.GVA_DB == nil {
		return fmt.Errorf("jwt blacklist load: db is nil")
	}
	if dr, err := utils.ParseDuration(global.GVA_CONFIG.JWT.ExpiresTime); err == nil && dr > 0 {
		cutoff := time.Now().Add(-dr)
		if err := global.GVA_DB.Unscoped().Where("created_at < ?", cutoff).Delete(&system.JwtBlacklist{}).Error; err != nil {
			return fmt.Errorf("prune expired jwt blacklist: %w", err)
		}
	}
	var data []string
	if err := global.GVA_DB.Model(&system.JwtBlacklist{}).Select("jwt").Find(&data).Error; err != nil {
		return fmt.Errorf("load jwt blacklist: %w", err)
	}
	for i := range data {
		global.BlackCache.SetDefault(data[i], struct{}{})
	}
	return nil
}
