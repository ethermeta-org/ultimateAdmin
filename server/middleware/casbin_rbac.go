package middleware

import (
	"strconv"

	"github.com/ethermeta-org/ultimateAdmin/server/global"
	"github.com/ethermeta-org/ultimateAdmin/server/model/common/response"
	"github.com/ethermeta-org/ultimateAdmin/server/utils"
	"github.com/gin-gonic/gin"
)

// CasbinHandler 拦截器
func CasbinHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		waitUse, err := utils.GetClaims(c)
		if err != nil || waitUse == nil {
			response.NoAuth("未登录或非法访问", c)
			c.Abort()
			return
		}
		e := utils.GetCasbin()
		if e == nil {
			response.FailWithMessage("权限引擎未初始化", c)
			c.Abort()
			return
		}
		obj := utils.CleanCasbinObj(c.Request.URL.Path, global.GVA_CONFIG.System.RouterPrefix)
		act := c.Request.Method
		sub := strconv.Itoa(int(waitUse.AuthorityId))
		success, enfErr := e.Enforce(sub, obj, act)
		if enfErr != nil || !success {
			response.FailWithDetailed(gin.H{}, "权限不足", c)
			c.Abort()
			return
		}
		c.Next()
	}
}
