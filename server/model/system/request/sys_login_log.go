package request

import (
	"github.com/ethermeta-org/ultimateAdmin/server/model/common/request"
)

type SysLoginLogSearch struct {
	Username string `json:"username" form:"username"`
	Status   *bool  `json:"status" form:"status"`
	request.PageInfo
}
