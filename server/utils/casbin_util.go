package utils

import (
	"fmt"
	"path"
	"strings"
	"sync"
	"time"

	"github.com/casbin/casbin/v3"
	"github.com/casbin/casbin/v3/model"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	"github.com/ethermeta-org/ultimateAdmin/server/global"
	"gorm.io/gorm"
)

const casbinCacheTTL = time.Hour

var (
	casbinMu             sync.RWMutex
	syncedCachedEnforcer *casbin.SyncedCachedEnforcer
)

const casbinModelText = `
[request_definition]
r = sub, obj, act

[policy_definition]
p = sub, obj, act

[role_definition]
g = _, _

[policy_effect]
e = some(where (p.eft == allow))

[matchers]
m = r.sub == p.sub && keyMatch2(r.obj,p.obj) && r.act == p.act
`

func initCasbinLocked(db *gorm.DB) error {
	if db == nil {
		return fmt.Errorf("init casbin: db is nil")
	}
	a, err := gormadapter.NewAdapterByDB(db)
	if err != nil {
		return fmt.Errorf("init casbin adapter: %w", err)
	}
	m, err := model.NewModelFromString(casbinModelText)
	if err != nil {
		return fmt.Errorf("parse casbin model: %w", err)
	}
	enforcer, err := casbin.NewSyncedCachedEnforcer(m, a)
	if err != nil {
		return fmt.Errorf("create casbin enforcer: %w", err)
	}
	enforcer.SetExpireTime(casbinCacheTTL)
	if err := enforcer.LoadPolicy(); err != nil {
		return fmt.Errorf("load casbin policy: %w", err)
	}
	syncedCachedEnforcer = enforcer
	return nil
}

func InitCasbin(db *gorm.DB) error {
	casbinMu.Lock()
	defer casbinMu.Unlock()
	return initCasbinLocked(db)
}

func ResetCasbin() {
	casbinMu.Lock()
	syncedCachedEnforcer = nil
	casbinMu.Unlock()
}

func GetCasbin() *casbin.SyncedCachedEnforcer {
	casbinMu.RLock()
	e := syncedCachedEnforcer
	casbinMu.RUnlock()
	if e != nil {
		return e
	}
	casbinMu.Lock()
	defer casbinMu.Unlock()
	if syncedCachedEnforcer == nil && global.GVA_DB != nil {
		_ = initCasbinLocked(global.GVA_DB)
	}
	return syncedCachedEnforcer
}

// CleanCasbinObj normalizes a request path and strips RouterPrefix before Casbin matching.
func CleanCasbinObj(reqPath, prefix string) string {
	clean := path.Clean("/" + strings.TrimPrefix(reqPath, "/"))
	if prefix != "" {
		cleanPrefix := path.Clean("/" + strings.TrimPrefix(prefix, "/"))
		if cleanPrefix != "/" {
			if clean == cleanPrefix {
				return "/"
			}
			clean = strings.TrimPrefix(clean, cleanPrefix)
		}
	}
	if clean == "" || clean == "." {
		return "/"
	}
	return clean
}
