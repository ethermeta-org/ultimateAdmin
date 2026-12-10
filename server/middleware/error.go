package middleware

import (
	"errors"
	"net"
	"net/http"
	"os"
	"runtime/debug"
	"strings"

	"github.com/ethermeta-org/ultimateAdmin/server/global"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// GinRecovery recovers panics cleanly without logging auth headers, cookies, or query secrets.
func GinRecovery(stack bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				var brokenPipe bool
				if ne, ok := err.(*net.OpError); ok {
					var se *os.SyscallError
					if errors.As(ne.Err, &se) {
						msg := strings.ToLower(se.Error())
						if strings.Contains(msg, "broken pipe") || strings.Contains(msg, "connection reset by peer") {
							brokenPipe = true
						}
					}
				}

				reqMethod := c.Request.Method
				reqPath := c.Request.URL.Path
				if brokenPipe {
					global.GVA_LOG.Error("http broken pipe",
						zap.String("method", reqMethod),
						zap.String("path", reqPath),
						zap.Any("error", err),
					)
					if e, ok := err.(error); ok {
						_ = c.Error(e)
					}
					c.Abort()
					return
				}

				fields := []zap.Field{
					zap.String("method", reqMethod),
					zap.String("path", reqPath),
					zap.Any("error", err),
				}
				if stack {
					fields = append(fields, zap.ByteString("stack", debug.Stack()))
				}
				global.GVA_LOG.Error("[Recovery from panic]", fields...)
				c.AbortWithStatus(http.StatusInternalServerError)
			}
		}()
		c.Next()
	}
}
