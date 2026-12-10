package controller

import (
	"errors"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/ethermeta-org/ultimateAdmin/server/global"
	"github.com/ethermeta-org/ultimateAdmin/server/model/common/response"
	systemReq "github.com/ethermeta-org/ultimateAdmin/server/model/system/request"
	"github.com/ethermeta-org/ultimateAdmin/server/utils"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

const (
	historyWindow5m      = 5 * time.Minute
	historyWindow15m     = 15 * time.Minute
	historyWindow1h      = 1 * time.Hour
	defaultHistoryWindow = historyWindow15m
	maxHistoryPoints     = 720

	wsReadBufferSize  = 1024
	wsWriteBufferSize = 8192
	wsMaxReadBytes    = 4096
	wsWriteTimeout    = 3 * time.Second
	wsPongTimeout     = 60 * time.Second
	wsPingPeriod      = 25 * time.Second
)

func (h *Hub) RegisterRoutes(privateGroup, publicGroup *gin.RouterGroup) {
	privateGroup.GET("/controller/overview", h.handleOverview)
	privateGroup.GET("/monitor/snapshot", h.handleSnapshot)
	privateGroup.GET("/monitor/history", h.handleHistory)
	// WebSocket authenticates before upgrade via header, Sec-WebSocket-Protocol (bearer), or same-origin cookie.
	publicGroup.GET("/monitor/ws", h.handleWS)
}

func (h *Hub) handleOverview(c *gin.Context) {
	ov, err := h.Overview(c.Request.Context())
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(ov, "获取成功", c)
}

func (h *Hub) handleSnapshot(c *gin.Context) {
	snap, ok := h.Snapshot()
	if !ok {
		response.OkWithDetailed(MonitorSample{
			TimestampMs: time.Now().UnixMilli(),
			OS:          h.collector.Collect(),
		}, "获取成功", c)
		return
	}
	response.OkWithDetailed(snap, "获取成功", c)
}

func (h *Hub) handleHistory(c *gin.Context) {
	window := parseWindowParam(c.Query("window"))
	points := maxHistoryPoints
	if pStr := c.Query("points"); pStr != "" {
		if p, err := strconv.Atoi(pStr); err == nil && p > 0 && p < maxHistoryPoints {
			points = p
		}
	}
	samples := h.History(window, points)
	response.OkWithDetailed(gin.H{
		"window":  window.String(),
		"samples": samples,
	}, "获取成功", c)
}

func parseWindowParam(raw string) time.Duration {
	switch strings.TrimSpace(raw) {
	case "5m":
		return historyWindow5m
	case "15m":
		return historyWindow15m
	case "1h", "60m":
		return historyWindow1h
	default:
		return defaultHistoryWindow
	}
}

func (h *Hub) handleWS(c *gin.Context) {
	token, claims, subproto, statusCode, errMsg := authenticateWS(c)
	if claims == nil {
		if statusCode == http.StatusForbidden {
			c.JSON(http.StatusForbidden, response.Response{Code: response.ERROR, Msg: errMsg})
		} else {
			c.JSON(http.StatusUnauthorized, response.Response{Code: response.ERROR, Msg: errMsg})
		}
		return
	}

	upgrader := websocket.Upgrader{
		ReadBufferSize:  wsReadBufferSize,
		WriteBufferSize: wsWriteBufferSize,
		CheckOrigin:     checkWSOrigin,
	}
	var respHeader http.Header
	if subproto != "" {
		respHeader = http.Header{"Sec-WebSocket-Protocol": []string{subproto}}
	}

	subID, ch, err := h.Subscribe()
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, response.Response{Code: response.ERROR, Msg: err.Error()})
		return
	}
	defer h.Unsubscribe(subID)

	conn, err := upgrader.Upgrade(c.Writer, c.Request, respHeader)
	if err != nil {
		return
	}
	if !h.trackWS(conn) {
		_ = conn.Close()
		return
	}
	defer h.untrackWS(conn)

	// Drain client control/close frames so peer close and pong timeouts work reliably.
	readDone := make(chan struct{})
	conn.SetReadLimit(wsMaxReadBytes)
	_ = conn.SetReadDeadline(time.Now().Add(wsPongTimeout))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(wsPongTimeout))
	})
	go func() {
		defer close(readDone)
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}()
	defer func() {
		_ = conn.Close()
		<-readDone
	}()

	if latest, ok := h.Snapshot(); ok {
		_ = conn.SetWriteDeadline(time.Now().Add(wsWriteTimeout))
		if err := conn.WriteJSON(latest); err != nil {
			return
		}
	}

	pingTicker := time.NewTicker(wsPingPeriod)
	defer pingTicker.Stop()

	for {
		select {
		case <-readDone:
			return
		case <-c.Request.Context().Done():
			return
		case frame, ok := <-ch:
			if !ok {
				return
			}
			_ = conn.SetWriteDeadline(time.Now().Add(wsWriteTimeout))
			var writeErr error
			if frame.Prepared != nil {
				writeErr = conn.WritePreparedMessage(frame.Prepared)
			} else {
				writeErr = conn.WriteJSON(frame.Sample)
			}
			if writeErr != nil {
				return
			}
		case <-pingTicker.C:
			if !wsSessionStillValid(token, claims) {
				_ = conn.WriteControl(
					websocket.CloseMessage,
					websocket.FormatCloseMessage(websocket.ClosePolicyViolation, "session expired"),
					time.Now().Add(wsWriteTimeout),
				)
				return
			}
			_ = conn.SetWriteDeadline(time.Now().Add(wsWriteTimeout))
			if err := conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(wsWriteTimeout)); err != nil {
				return
			}
		}
	}
}

func wsSessionStillValid(token string, claims *systemReq.CustomClaims) bool {
	if claims == nil {
		return false
	}
	if claims.ExpiresAt != nil && time.Now().After(claims.ExpiresAt.Time) {
		return false
	}
	if _, blacklisted := global.BlackCache.Get(token); blacklisted {
		return false
	}
	return utils.VerifyActiveUser(global.GVA_DB, claims.BaseClaims.ID, claims.AuthorityId)
}

func authenticateWS(c *gin.Context) (tok string, claims *systemReq.CustomClaims, echoSubproto string, statusCode int, msg string) {
	token, subproto, fromCookie := extractWSToken(c.Request)
	if token == "" {
		return "", nil, "", http.StatusUnauthorized, "未登录或非法访问，请登录"
	}
	if fromCookie && !utils.SameOriginRequest(c.Request) {
		return "", nil, "", http.StatusForbidden, "跨站 WebSocket 请求被拒绝"
	}
	if _, blacklisted := global.BlackCache.Get(token); blacklisted {
		return "", nil, "", http.StatusUnauthorized, "令牌已失效"
	}
	parsed, err := utils.NewJWT().ParseToken(token)
	if err != nil || parsed == nil {
		if errors.Is(err, utils.TokenExpired) {
			return "", nil, "", http.StatusUnauthorized, "登录已过期，请重新登录"
		}
		return "", nil, "", http.StatusUnauthorized, "无效令牌"
	}
	if !utils.VerifyActiveUser(global.GVA_DB, parsed.BaseClaims.ID, parsed.AuthorityId) {
		return "", nil, "", http.StatusUnauthorized, "账户已被禁用或角色已变更，请重新登录"
	}
	e := utils.GetCasbin()
	if e == nil {
		return "", nil, "", http.StatusForbidden, "权限引擎未初始化"
	}
	obj := utils.CleanCasbinObj(c.Request.URL.Path, global.GVA_CONFIG.System.RouterPrefix)
	ok, enfErr := e.Enforce(strconv.Itoa(int(parsed.AuthorityId)), obj, http.MethodGet)
	if enfErr != nil || !ok {
		return "", nil, "", http.StatusForbidden, "权限不足"
	}
	return token, parsed, subproto, http.StatusOK, ""
}

func extractWSToken(r *http.Request) (token string, echoSubproto string, fromCookie bool) {
	if tok := strings.TrimSpace(r.Header.Get("x-token")); tok != "" {
		return tok, "", false
	}
	if protoHeader := r.Header.Get("Sec-WebSocket-Protocol"); protoHeader != "" {
		parts := strings.Split(protoHeader, ",")
		for i := range parts {
			p := strings.TrimSpace(parts[i])
			if strings.EqualFold(p, "bearer") && i+1 < len(parts) {
				tok := strings.TrimSpace(parts[i+1])
				if tok != "" {
					return tok, "bearer", false
				}
			}
		}
	}
	if cookie, err := r.Cookie("x-token"); err == nil && strings.TrimSpace(cookie.Value) != "" {
		return strings.TrimSpace(cookie.Value), "", true
	}
	return "", "", false
}

func checkWSOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	if utils.SameOriginRequest(r) {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil {
		return false
	}
	host := u.Hostname()
	reqHost, _, err := net.SplitHostPort(r.Host)
	if err != nil {
		reqHost = r.Host
	}
	return isLoopbackHost(host) && isLoopbackHost(reqHost)
}

func isLoopbackHost(h string) bool {
	if strings.EqualFold(h, "localhost") {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}
