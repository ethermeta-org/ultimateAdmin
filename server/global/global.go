package global

import (
	"github.com/ethermeta-org/ultimateAdmin/server/config"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"golang.org/x/sync/singleflight"
	"gorm.io/gorm"
)

var (
	GVA_DB                  *gorm.DB
	GVA_CONFIG              config.Server
	GVA_LOG                 = zap.NewNop()
	GVA_Concurrency_Control = &singleflight.Group{}
	GVA_ROUTERS             gin.RoutesInfo
	BlackCache              *TTLCache = NewTTLCache(defaultCacheTTL, 0)
)
