package request

import (
	"github.com/ethermeta-org/ultimateAdmin/server/global"
	"github.com/ethermeta-org/ultimateAdmin/server/model/system"
)

type AddMenuAuthorityInfo struct {
	Menus       []system.SysBaseMenu `json:"menus"`
	AuthorityId uint                 `json:"authorityId"`
}

type SetMenuAuthorities struct {
	MenuId       uint   `json:"menuId" form:"menuId"`
	AuthorityIds []uint `json:"authorityIds" form:"authorityIds"`
}

func DefaultMenu() []system.SysBaseMenu {
	return []system.SysBaseMenu{{
		GVA_MODEL: global.GVA_MODEL{ID: 1},
		ParentId:  0,
		Path:      "dashboard",
		Name:      "dashboard",
		Component: "view/dashboard/index.vue",
		Sort:      1,
		Meta: system.Meta{
			Title: "设备概览",
			Icon:  "odometer",
		},
	}}
}
