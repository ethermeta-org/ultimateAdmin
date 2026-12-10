package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"path"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ethermeta-org/ultimateAdmin/server/global"
	"github.com/ethermeta-org/ultimateAdmin/server/model/system"
	"github.com/ethermeta-org/ultimateAdmin/server/utils"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

const (
	maxAuditBodyLen      = 1024
	auditTruncatedSuffix = "..."
	auditSensitiveMarker = "[redacted]"
	auditFileMarker      = "[file]"
	auditTruncatedMarker = "[truncated]"
)

var sensitiveAuditSuffixes = []string{
	"/base/login",
	"/user/changePassword",
	"/user/resetPassword",
	"/user/admin_register",
}

func isSensitiveAuditPath(p string) bool {
	cleaned := path.Clean("/" + strings.TrimPrefix(p, "/"))
	for _, s := range sensitiveAuditSuffixes {
		if strings.HasSuffix(cleaned, s) {
			return true
		}
	}
	return false
}

func truncateUTF8(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	cut := maxBytes
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + auditTruncatedSuffix
}

func OperationRecord() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.IsWebsocket() {
			c.Next()
			return
		}

		cleanPath := path.Clean("/" + strings.TrimPrefix(c.Request.URL.Path, "/"))
		sensitive := isSensitiveAuditPath(cleanPath)

		var recordBody string
		switch {
		case sensitive:
			recordBody = auditSensitiveMarker
		case strings.Contains(c.GetHeader("Content-Type"), "multipart/form-data"):
			recordBody = auditFileMarker
		case c.Request.Method != http.MethodGet && c.Request.Body != nil:
			orig := c.Request.Body
			peek, err := io.ReadAll(io.LimitReader(orig, maxAuditBodyLen+1))
			if err != nil {
				global.GVA_LOG.Error("read body from request error:", zap.Error(err))
			} else {
				c.Request.Body = struct {
					io.Reader
					io.Closer
				}{
					Reader: io.MultiReader(bytes.NewReader(peek), orig),
					Closer: orig,
				}
				if len(peek) > maxAuditBodyLen {
					recordBody = auditTruncatedMarker
				} else {
					recordBody = string(peek)
				}
			}
		default:
			q := c.Request.URL.Query()
			m := make(map[string]string, len(q))
			for k, vals := range q {
				if len(vals) > 0 {
					m[k] = vals[0]
				}
			}
			encoded, _ := json.Marshal(m)
			recordBody = truncateUTF8(string(encoded), maxAuditBodyLen)
		}

		var userId int
		if claims, err := utils.GetClaims(c); err == nil && claims != nil {
			userId = int(claims.BaseClaims.ID)
		}

		record := system.SysOperationRecord{
			Ip:     c.ClientIP(),
			Method: c.Request.Method,
			Path:   cleanPath,
			Agent:  c.Request.UserAgent(),
			UserID: userId,
			Body:   recordBody,
		}

		writer := &responseBodyWriter{
			ResponseWriter: c.Writer,
			body:           &bytes.Buffer{},
		}
		c.Writer = writer
		now := time.Now()

		c.Next()

		record.Latency = time.Since(now)
		record.ErrorMessage = c.Errors.ByType(gin.ErrorTypePrivate).String()
		record.Status = c.Writer.Status()
		record.Resp = truncateUTF8(writer.body.String(), maxAuditBodyLen)

		if global.GVA_DB != nil {
			if err := global.GVA_DB.Create(&record).Error; err != nil {
				global.GVA_LOG.Error("create operation record error:", zap.Error(err))
			}
		}
	}
}

type responseBodyWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (r *responseBodyWriter) Write(b []byte) (int, error) {
	if remain := (maxAuditBodyLen + 1) - r.body.Len(); remain > 0 {
		if len(b) > remain {
			r.body.Write(b[:remain])
		} else {
			r.body.Write(b)
		}
	}
	return r.ResponseWriter.Write(b)
}
