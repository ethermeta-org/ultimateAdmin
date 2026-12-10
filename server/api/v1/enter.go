package v1

import (
	"github.com/ethermeta-org/ultimateAdmin/server/api/v1/system"
)

var ApiGroupApp = new(ApiGroup)

type ApiGroup struct {
	SystemApiGroup system.ApiGroup
}
