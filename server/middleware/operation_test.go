package middleware

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/ethermeta-org/ultimateAdmin/server/global"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func TestIsSensitiveAuditPath(t *testing.T) {
	cases := []struct {
		path string
		want bool
	}{
		{"/api/base/login", true},
		{"//api/base/login", true},
		{"/api/../api/user/changePassword", true},
		{"/user/resetPassword", true},
		{"/api/user/admin_register", true},
		{"/api/user/getUserList", false},
		{"/api/monitor/snapshot", false},
	}
	for _, tc := range cases {
		if got := isSensitiveAuditPath(tc.path); got != tc.want {
			t.Errorf("isSensitiveAuditPath(%q) = %v, want %v", tc.path, got, tc.want)
		}
	}
}

func TestTruncateUTF8(t *testing.T) {
	if got := truncateUTF8("hello", maxAuditBodyLen); got != "hello" {
		t.Fatalf("short string changed: %q", got)
	}
	longASCII := strings.Repeat("a", maxAuditBodyLen+50)
	gotASCII := truncateUTF8(longASCII, maxAuditBodyLen)
	if len(gotASCII) != maxAuditBodyLen+len(auditTruncatedSuffix) || !strings.HasSuffix(gotASCII, auditTruncatedSuffix) {
		t.Fatalf("unexpected ASCII truncation: len=%d suffix=%q", len(gotASCII), gotASCII[len(gotASCII)-3:])
	}

	// 342 * 3 = 1026 bytes (> maxAuditBodyLen=1024), must cut on rune boundary (1023 bytes).
	longUTF8 := strings.Repeat("中", 342)
	gotUTF8 := truncateUTF8(longUTF8, maxAuditBodyLen)
	if !utf8.ValidString(gotUTF8) {
		t.Fatalf("truncated UTF-8 string is invalid")
	}
	trimmed := strings.TrimSuffix(gotUTF8, auditTruncatedSuffix)
	if len(trimmed) > maxAuditBodyLen || len(trimmed)%3 != 0 {
		t.Fatalf("expected valid 3-byte rune boundary <= %d, got %d", maxAuditBodyLen, len(trimmed))
	}
}

func TestResponseBodyWriterCap(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	w := &responseBodyWriter{
		ResponseWriter: c.Writer,
		body:           &bytes.Buffer{},
	}
	payload := bytes.Repeat([]byte("x"), maxAuditBodyLen*2)
	n, err := w.Write(payload)
	if err != nil || n != len(payload) {
		t.Fatalf("Write returned (%d, %v), want (%d, nil)", n, err, len(payload))
	}
	if rec.Body.Len() != len(payload) {
		t.Fatalf("underlying writer len = %d, want %d", rec.Body.Len(), len(payload))
	}
	if w.body.Len() != maxAuditBodyLen+1 {
		t.Fatalf("captured audit buffer len = %d, want %d", w.body.Len(), maxAuditBodyLen+1)
	}
}

func TestOperationRecordPreservesRequestBody(t *testing.T) {
	gin.SetMode(gin.TestMode)
	prevLog, prevDB := global.GVA_LOG, global.GVA_DB
	global.GVA_LOG = zap.NewNop()
	global.GVA_DB = nil
	t.Cleanup(func() {
		global.GVA_LOG = prevLog
		global.GVA_DB = prevDB
	})

	r := gin.New()
	r.Use(OperationRecord())
	r.POST("/api/test/echo", func(c *gin.Context) {
		raw, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		c.Data(http.StatusOK, "application/octet-stream", raw)
	})
	r.POST("/api/base/login", func(c *gin.Context) {
		raw, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		c.Data(http.StatusOK, "application/json", raw)
	})

	r.NoRoute(func(c *gin.Context) {
		raw, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		c.Data(http.StatusOK, "application/json", raw)
	})

	for _, tc := range []struct {
		name string
		path string
		body []byte
	}{
		{"small", "/api/test/echo", []byte(`{"hello":"world"}`)},
		{"oversized", "/api/test/echo", bytes.Repeat([]byte("A"), maxAuditBodyLen*3)},
		{"sensitive-login", "/api/base/login", []byte(`{"username":"a","password":"b"}`)},
		{"sensitive-cleaned", "//api/../api/base/login", []byte(`{"username":"a","password":"b"}`)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, tc.path, bytes.NewReader(tc.body))
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", rec.Code)
			}
			if !bytes.Equal(rec.Body.Bytes(), tc.body) {
				t.Fatalf("handler received len=%d, want len=%d", rec.Body.Len(), len(tc.body))
			}
		})
	}
}
