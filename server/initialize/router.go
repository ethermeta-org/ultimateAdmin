package initialize

import (
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/ethermeta-org/ultimateAdmin/server/global"
	"github.com/ethermeta-org/ultimateAdmin/server/middleware"
	"github.com/ethermeta-org/ultimateAdmin/server/model/common/response"
	"github.com/ethermeta-org/ultimateAdmin/server/router"
	"github.com/ethermeta-org/ultimateAdmin/server/webdist"
	"github.com/gin-gonic/gin"
)

const maxRequestBodyBytes int64 = 1 << 20 // 1 MiB cap for control-plane JSON payloads

type RouterRegistrar func(privateGroup, publicGroup *gin.RouterGroup)

func Routers(webDir string, extra ...RouterRegistrar) (*gin.Engine, func() error, error) {
	r := gin.New()
	if err := r.SetTrustedProxies(nil); err != nil {
		return nil, nil, fmt.Errorf("disable trusted proxies: %w", err)
	}
	r.Use(middleware.GinRecovery(true))
	r.Use(requestBodyLimitMiddleware(maxRequestBodyBytes))
	if gin.Mode() == gin.DebugMode {
		r.Use(gin.Logger())
	}

	prefix := global.GVA_CONFIG.System.RouterPrefix
	PublicGroup := r.Group(prefix)
	PrivateGroup := r.Group(prefix)
	PrivateGroup.Use(middleware.JWTAuth()).Use(middleware.CasbinHandler())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, "ok")
	})
	if prefix != "" {
		PublicGroup.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, "ok")
		})
	}

	systemRouter := router.RouterGroupApp.System
	systemRouter.InitBaseRouter(PublicGroup)

	systemRouter.InitApiRouter(PrivateGroup, PublicGroup)
	systemRouter.InitJwtRouter(PrivateGroup)
	systemRouter.InitUserRouter(PrivateGroup)
	systemRouter.InitMenuRouter(PrivateGroup)
	systemRouter.InitCasbinRouter(PrivateGroup)
	systemRouter.InitAuthorityRouter(PrivateGroup)
	systemRouter.InitSysOperationRecordRouter(PrivateGroup)
	systemRouter.InitAuthorityBtnRouterRouter(PrivateGroup)
	systemRouter.InitLoginLogRouter(PrivateGroup)

	for _, reg := range extra {
		if reg != nil {
			reg(PrivateGroup, PublicGroup)
		}
	}

	global.GVA_ROUTERS = r.Routes()
	cleanup, err := registerSPAHandler(r, prefix, webDir)
	if err != nil {
		return nil, nil, err
	}
	return r, cleanup, nil
}

func requestBodyLimitMiddleware(limitBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Body != nil && !c.IsWebsocket() {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limitBytes)
		}
		c.Next()
	}
}

func registerSPAHandler(r *gin.Engine, apiPrefix, webDir string) (func() error, error) {
	var distFS fs.FS
	var root *os.Root
	if webDir != "" {
		opened, err := os.OpenRoot(filepath.Clean(webDir))
		if err != nil {
			return nil, fmt.Errorf("open web dir %s: %w", webDir, err)
		}
		root = opened
		distFS = root.FS()
	} else {
		sub, err := fs.Sub(webdist.FS, "dist")
		if err != nil {
			return nil, fmt.Errorf("open embedded webdist: %w", err)
		}
		distFS = sub
	}
	fileSrv := http.FileServer(http.FS(distFS))
	cleanPrefix := ""
	if apiPrefix != "" {
		cleanPrefix = path.Clean("/" + strings.TrimPrefix(apiPrefix, "/"))
	}

	r.NoRoute(func(c *gin.Context) {
		cleanAbs := path.Clean("/" + c.Request.URL.Path)
		if cleanPrefix != "" && (cleanAbs == cleanPrefix || strings.HasPrefix(cleanAbs, cleanPrefix+"/")) {
			c.JSON(http.StatusNotFound, gin.H{"code": response.ERROR, "msg": "not found"})
			return
		}
		if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
			c.Status(http.StatusMethodNotAllowed)
			return
		}
		clean := strings.TrimPrefix(cleanAbs, "/")
		if clean == "" {
			serveEmbedFile(c, distFS, "index.html")
			return
		}
		// Reject dotfiles like .git or .env
		for _, seg := range strings.Split(clean, "/") {
			if strings.HasPrefix(seg, ".") {
				c.Status(http.StatusNotFound)
				return
			}
		}
		if info, err := fs.Stat(distFS, clean); err == nil && !info.IsDir() {
			reqCopy := c.Request.Clone(c.Request.Context())
			urlCopy := *c.Request.URL
			urlCopy.Path = cleanAbs
			reqCopy.URL = &urlCopy
			fileSrv.ServeHTTP(c.Writer, reqCopy)
			return
		}
		if strings.HasPrefix(clean, "assets/") {
			c.Status(http.StatusNotFound)
			return
		}
		serveEmbedFile(c, distFS, "index.html")
	})

	if root != nil {
		return root.Close, nil
	}
	return nil, nil
}

func serveEmbedFile(c *gin.Context, fsys fs.FS, name string) {
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}
	c.Data(http.StatusOK, "text/html; charset=utf-8", data)
}
