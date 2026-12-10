package request

type CasbinInfo struct {
	Path   string `json:"path"`
	Method string `json:"method"`
}

type CasbinInReceive struct {
	AuthorityId uint         `json:"authorityId"`
	CasbinInfos []CasbinInfo `json:"casbinInfos"`
}

func DefaultCasbin() []CasbinInfo {
	return []CasbinInfo{
		{Path: "/menu/getMenu", Method: "POST"},
		{Path: "/jwt/jsonInBlacklist", Method: "POST"},
		{Path: "/user/changePassword", Method: "POST"},
		{Path: "/user/setUserAuthority", Method: "POST"},
		{Path: "/user/getUserInfo", Method: "GET"},
		{Path: "/user/setSelfInfo", Method: "PUT"},
		{Path: "/user/setSelfSetting", Method: "PUT"},
		{Path: "/controller/overview", Method: "GET"},
		{Path: "/monitor/snapshot", Method: "GET"},
		{Path: "/monitor/history", Method: "GET"},
		{Path: "/monitor/ws", Method: "GET"},
	}
}
