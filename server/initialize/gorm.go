package initialize

import (
	"github.com/ethermeta-org/ultimateAdmin/server/global"
	"github.com/ethermeta-org/ultimateAdmin/server/model/system"
	"gorm.io/gorm"
)

func Gorm() (*gorm.DB, error) {
	return GormSqlite()
}

func RegisterTables(db *gorm.DB) error {
	if db == nil || global.GVA_CONFIG.System.DisableAutoMigrate {
		return nil
	}
	return db.AutoMigrate(
		system.SysApi{},
		system.SysIgnoreApi{},
		system.SysUser{},
		system.SysBaseMenu{},
		system.JwtBlacklist{},
		system.SysAuthority{},
		system.SysOperationRecord{},
		system.SysBaseMenuParameter{},
		system.SysBaseMenuBtn{},
		system.SysAuthorityBtn{},
		system.SysLoginLog{},
	)
}
