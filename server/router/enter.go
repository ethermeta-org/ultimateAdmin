package router

import (
	"github.com/ethermeta-org/ultimateAdmin/server/router/system"
)

var RouterGroupApp = new(RouterGroup)

type RouterGroup struct {
	System system.RouterGroup
}
