package response

import (
	"github.com/ethermeta-org/ultimateAdmin/server/model/system/request"
)

type PolicyPathResponse struct {
	Paths []request.CasbinInfo `json:"paths"`
}
