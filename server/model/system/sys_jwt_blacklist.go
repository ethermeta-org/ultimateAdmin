package system

import (
	"github.com/ethermeta-org/ultimateAdmin/server/global"
)

type JwtBlacklist struct {
	global.GVA_MODEL
	Jwt string `gorm:"type:text;comment:jwt"`
}
