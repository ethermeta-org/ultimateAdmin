package request

import (
	"github.com/ethermeta-org/ultimateAdmin/server/model/common/request"
	"github.com/ethermeta-org/ultimateAdmin/server/model/system"
)

type SysOperationRecordSearch struct {
	system.SysOperationRecord
	request.PageInfo
}
