package middleware

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/ethermeta-org/ultimateAdmin/server/global"
	"github.com/ethermeta-org/ultimateAdmin/server/model/common/response"
	"github.com/ethermeta-org/ultimateAdmin/server/utils"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.Request.Header.Get("x-token")
		usedCookie := false
		if token == "" {
			if tok, err := c.Cookie("x-token"); err == nil && tok != "" {
				token = tok
				usedCookie = true
			}
		}
		if token == "" {
			response.NoAuth("未登录或非法访问，请登录", c)
			c.Abort()
			return
		}
		if usedCookie && c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead && !utils.SameOriginRequest(c.Request) {
			response.NoAuth("跨站请求被拒绝", c)
			c.Abort()
			return
		}
		if isBlacklist(token) {
			response.NoAuth("您的帐户异地登陆或令牌失效", c)
			utils.ClearToken(c)
			c.Abort()
			return
		}
		j := utils.NewJWT()
		claims, err := j.ParseToken(token)
		if err != nil {
			if errors.Is(err, utils.TokenExpired) {
				response.NoAuth("登录已过期，请重新登录", c)
				utils.ClearToken(c)
				c.Abort()
				return
			}
			response.NoAuth(err.Error(), c)
			utils.ClearToken(c)
			c.Abort()
			return
		}

		if !utils.VerifyActiveUser(global.GVA_DB, claims.BaseClaims.ID, claims.AuthorityId) {
			response.NoAuth("账户已被禁用或角色已变更，请重新登录", c)
			utils.ClearToken(c)
			c.Abort()
			return
		}

		c.Set("claims", claims)
		if claims.ExpiresAt != nil && claims.ExpiresAt.Unix()-time.Now().Unix() < claims.BufferTime {
			dr, err := utils.ParseDuration(global.GVA_CONFIG.JWT.ExpiresTime)
			if err == nil && dr > 0 {
				claims.ExpiresAt = jwt.NewNumericDate(time.Now().Add(dr))
				if newToken, err := j.CreateTokenByOldToken(token, *claims); err == nil {
					if newClaims, err := j.ParseToken(newToken); err == nil && newClaims.ExpiresAt != nil {
						c.Header("new-token", newToken)
						c.Header("new-expires-at", strconv.FormatInt(newClaims.ExpiresAt.Unix(), 10))
						utils.SetToken(c, newToken, int(dr.Seconds()))
					}
				}
			}
		}
		c.Next()
	}
}

func isBlacklist(jwt string) bool {
	_, ok := global.BlackCache.Get(jwt)
	return ok
}
