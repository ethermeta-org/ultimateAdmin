package utils

import (
	"net"
	"net/http"
	"net/url"
	"strings"

	"github.com/ethermeta-org/ultimateAdmin/server/model/system"
	systemReq "github.com/ethermeta-org/ultimateAdmin/server/model/system/request"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const cookieDeleteMaxAge = -1

// VerifyActiveUser confirms a user still exists, is active, and holds the expected authority.
func VerifyActiveUser(db *gorm.DB, userID, authorityID uint) bool {
	if db == nil {
		return true
	}
	var row struct {
		Enable      int
		AuthorityId uint
	}
	err := db.Model(&system.SysUser{}).
		Select("enable, authority_id").
		Where("id = ?", userID).
		First(&row).Error
	return err == nil && row.Enable == system.UserEnableActive && row.AuthorityId == authorityID
}

func setAuthCookie(c *gin.Context, token string, maxAge int) {
	host, _, err := net.SplitHostPort(c.Request.Host)
	if err != nil {
		host = c.Request.Host
	}
	secure := c.Request.TLS != nil
	c.SetSameSite(http.SameSiteLaxMode)
	if net.ParseIP(host) != nil {
		c.SetCookie("x-token", token, maxAge, "/", "", secure, false)
		return
	}
	c.SetCookie("x-token", token, maxAge, "/", host, secure, false)
}

func ClearToken(c *gin.Context) {
	setAuthCookie(c, "", cookieDeleteMaxAge)
}

func SetToken(c *gin.Context, token string, maxAge int) {
	setAuthCookie(c, token, maxAge)
}

// SameOriginRequest verifies Origin (scheme and host) matches the incoming request host and TLS state.
func SameOriginRequest(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil {
		return false
	}
	wantScheme := "http"
	if r.TLS != nil {
		wantScheme = "https"
	}
	return strings.EqualFold(u.Scheme, wantScheme) && strings.EqualFold(u.Host, r.Host)
}

func GetToken(c *gin.Context) string {
	token := c.Request.Header.Get("x-token")
	if token == "" {
		token, _ = c.Cookie("x-token")
	}
	return token
}

func GetClaims(c *gin.Context) (*systemReq.CustomClaims, error) {
	if cached, exists := c.Get("claims"); exists {
		if claims, ok := cached.(*systemReq.CustomClaims); ok && claims != nil {
			return claims, nil
		}
	}
	token := GetToken(c)
	if token == "" {
		return nil, TokenInvalid
	}
	return NewJWT().ParseToken(token)
}

// GetUserID 从Gin的Context中获取从jwt解析出来的用户ID
func GetUserID(c *gin.Context) uint {
	if claims, exists := c.Get("claims"); !exists {
		if cl, err := GetClaims(c); err != nil {
			return 0
		} else {
			return cl.BaseClaims.ID
		}
	} else {
		waitUse := claims.(*systemReq.CustomClaims)
		return waitUse.BaseClaims.ID
	}
}

// GetUserUuid 从Gin的Context中获取从jwt解析出来的用户UUID
func GetUserUuid(c *gin.Context) uuid.UUID {
	if claims, exists := c.Get("claims"); !exists {
		if cl, err := GetClaims(c); err != nil {
			return uuid.UUID{}
		} else {
			return cl.UUID
		}
	} else {
		waitUse := claims.(*systemReq.CustomClaims)
		return waitUse.UUID
	}
}

// GetUserAuthorityId 从Gin的Context中获取从jwt解析出来的用户角色id
func GetUserAuthorityId(c *gin.Context) uint {
	if claims, exists := c.Get("claims"); !exists {
		if cl, err := GetClaims(c); err != nil {
			return 0
		} else {
			return cl.AuthorityId
		}
	} else {
		waitUse := claims.(*systemReq.CustomClaims)
		return waitUse.AuthorityId
	}
}

// GetUserInfo 从Gin的Context中获取从jwt解析出来的用户角色id
func GetUserInfo(c *gin.Context) *systemReq.CustomClaims {
	if claims, exists := c.Get("claims"); !exists {
		if cl, err := GetClaims(c); err != nil {
			return nil
		} else {
			return cl
		}
	} else {
		waitUse := claims.(*systemReq.CustomClaims)
		return waitUse
	}
}

// GetUserName 从Gin的Context中获取从jwt解析出来的用户名
func GetUserName(c *gin.Context) string {
	if claims, exists := c.Get("claims"); !exists {
		if cl, err := GetClaims(c); err != nil {
			return ""
		} else {
			return cl.Username
		}
	} else {
		waitUse := claims.(*systemReq.CustomClaims)
		return waitUse.Username
	}
}

func LoginToken(user system.Login) (token string, claims systemReq.CustomClaims, err error) {
	j := NewJWT()
	claims = j.CreateClaims(systemReq.BaseClaims{
		UUID:        user.GetUUID(),
		ID:          user.GetUserId(),
		NickName:    user.GetNickname(),
		Username:    user.GetUsername(),
		AuthorityId: user.GetAuthorityId(),
	})
	token, err = j.CreateToken(claims)
	return
}
