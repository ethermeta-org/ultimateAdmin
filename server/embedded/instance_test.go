package embedded_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ethermeta-org/ultimateAdmin/server/embedded"
	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

type apiResp struct {
	Code int             `json:"code"`
	Data json.RawMessage `json:"data"`
	Msg  string          `json:"msg"`
}

func doJSON(t *testing.T, client *http.Client, method, url, token string, body any) (int, apiResp) {
	t.Helper()
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, url, r)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("x-token", token)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	var parsed apiResp
	_ = json.Unmarshal(raw, &parsed)
	return resp.StatusCode, parsed
}

func loginToken(t *testing.T, client *http.Client, baseURL, username, password string) (string, int, string) {
	t.Helper()
	code, resp := doJSON(t, client, http.MethodPost, baseURL+"/api/base/login", "", map[string]string{
		"username": username,
		"password": password,
	})
	if code != http.StatusOK || resp.Code != 0 {
		return "", resp.Code, resp.Msg
	}
	var data struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(resp.Data, &data); err != nil {
		t.Fatalf("unmarshal login data: %v", err)
	}
	return data.Token, resp.Code, resp.Msg
}

func TestInstanceBootstrapRBACAndRestart(t *testing.T) {
	dataDir := t.TempDir()
	opts := embedded.Options{
		ListenAddress: "127.0.0.1:0",
		DataDir:       dataDir,
		InitUsername:  "admin",
		InitPassword:  "Secret123!",
		Logger:        zap.NewNop(),
	}

	inst, err := embedded.New(opts)
	if err != nil {
		t.Fatalf("embedded.New: %v", err)
	}
	if err := inst.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	stopped := false
	defer func() {
		if !stopped {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			_ = inst.Stop(ctx)
		}
	}()

	// Verify SQLite & 0600 JWT secret created automatically.
	if _, err := os.Stat(filepath.Join(dataDir, "admin.db")); err != nil {
		t.Fatalf("admin.db missing: %v", err)
	}
	secInfo, err := os.Stat(filepath.Join(dataDir, "jwt.secret"))
	if err != nil {
		t.Fatalf("jwt.secret missing: %v", err)
	}
	if perm := secInfo.Mode().Perm(); perm != 0o600 {
		t.Fatalf("jwt.secret perm = %o, want 0600", perm)
	}
	secBytes, _ := os.ReadFile(filepath.Join(dataDir, "jwt.secret"))
	if strings.Contains(string(secBytes), "qmPlus") || len(strings.TrimSpace(string(secBytes))) < 32 {
		t.Fatalf("invalid generated jwt.secret")
	}

	baseURL := "http://" + inst.Addr()
	client := &http.Client{Timeout: 5 * time.Second}

	// Verify embedded SPA serving and /api 404 separation + dotfile block.
	for _, tc := range []struct {
		path       string
		wantStatus int
		wantSubstr string
	}{
		{"/", http.StatusOK, "ultimateController Admin"},
		{"/layout/dashboard", http.StatusOK, "ultimateController Admin"},
		{"/api/does-not-exist", http.StatusNotFound, "not found"},
		{"//api/does-not-exist", http.StatusNotFound, "not found"},
		{"/.env", http.StatusNotFound, ""},
	} {
		resp, err := client.Get(baseURL + tc.path)
		if err != nil {
			t.Fatalf("GET %s: %v", tc.path, err)
		}
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode != tc.wantStatus {
			t.Fatalf("GET %s status=%d want=%d", tc.path, resp.StatusCode, tc.wantStatus)
		}
		if tc.wantSubstr != "" && !strings.Contains(string(body), tc.wantSubstr) {
			t.Fatalf("GET %s body=%q want substring %q", tc.path, string(body), tc.wantSubstr)
		}
	}

	// Unauthenticated private endpoint must fail 401.
	if status, _ := doJSON(t, client, http.MethodGet, baseURL+"/api/user/getUserInfo", "", nil); status != http.StatusUnauthorized {
		t.Fatalf("unauthenticated getUserInfo status=%d want=401", status)
	}

	// Bad password rejected.
	if tok, code, _ := loginToken(t, client, baseURL, "admin", "wrong-pass"); code == 0 || tok != "" {
		t.Fatalf("expected bad password to fail, got code=%d tok=%q", code, tok)
	}

	// Admin login succeeds.
	adminToken, code, msg := loginToken(t, client, baseURL, "admin", "Secret123!")
	if code != 0 || adminToken == "" {
		t.Fatalf("admin login failed: code=%d msg=%s", code, msg)
	}

	// Admin can create a Viewer user (role 890).
	status, regResp := doJSON(t, client, http.MethodPost, baseURL+"/api/user/admin_register", adminToken, map[string]any{
		"userName":     "viewer1",
		"passWord":     "Viewer123!",
		"nickName":     "Viewer One",
		"authorityId":  890,
		"authorityIds": []uint{890},
		"enable":       1,
	})
	if status != http.StatusOK || regResp.Code != 0 {
		t.Fatalf("admin_register failed: status=%d code=%d msg=%s", status, regResp.Code, regResp.Msg)
	}

	// Admin can list users.
	status, listResp := doJSON(t, client, http.MethodPost, baseURL+"/api/user/getUserList", adminToken, map[string]any{
		"page":     1,
		"pageSize": 10,
	})
	if status != http.StatusOK || listResp.Code != 0 {
		t.Fatalf("getUserList failed: status=%d code=%d msg=%s", status, listResp.Code, listResp.Msg)
	}

	// Viewer can read self info but cannot register users (Casbin RBAC).
	viewerToken, code, msg := loginToken(t, client, baseURL, "viewer1", "Viewer123!")
	if code != 0 || viewerToken == "" {
		t.Fatalf("viewer login failed: code=%d msg=%s", code, msg)
	}
	status, infoResp := doJSON(t, client, http.MethodGet, baseURL+"/api/user/getUserInfo", viewerToken, nil)
	if status != http.StatusOK || infoResp.Code != 0 {
		t.Fatalf("viewer getUserInfo failed: status=%d code=%d msg=%s", status, infoResp.Code, infoResp.Msg)
	}
	status, denyResp := doJSON(t, client, http.MethodPost, baseURL+"/api/user/admin_register", viewerToken, map[string]any{
		"userName":     "viewer2",
		"passWord":     "Viewer123!",
		"nickName":     "Viewer Two",
		"authorityId":  890,
		"authorityIds": []uint{890},
		"enable":       1,
	})
	if status != http.StatusOK || denyResp.Code == 0 {
		t.Fatalf("expected viewer admin_register to be denied by Casbin, got status=%d code=%d", status, denyResp.Code)
	}

	// Stop cleanly and restart on the same DataDir (idempotent reboot).
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	if err := inst.Stop(ctx); err != nil {
		cancel()
		t.Fatalf("Stop: %v", err)
	}
	cancel()
	stopped = true

	inst2, err := embedded.New(opts)
	if err != nil {
		t.Fatalf("second New: %v", err)
	}
	if err := inst2.Start(); err != nil {
		t.Fatalf("second Start: %v", err)
	}
	defer func() {
		c2, cancel2 := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel2()
		_ = inst2.Stop(c2)
	}()

	baseURL2 := "http://" + inst2.Addr()
	if tok, code, msg := loginToken(t, client, baseURL2, "viewer1", "Viewer123!"); code != 0 || tok == "" {
		t.Fatalf("viewer login after restart failed: code=%d msg=%s", code, msg)
	}
}

func startTestInstance(t *testing.T, opts embedded.Options) *embedded.Instance {
	t.Helper()
	inst, err := embedded.New(opts)
	if err != nil {
		t.Fatalf("embedded.New: %v", err)
	}
	if err := inst.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = inst.Stop(ctx)
	})
	return inst
}

func TestInstanceGeneratedInitialPasswordAndPermissions(t *testing.T) {
	dataDir := t.TempDir()
	inst := startTestInstance(t, embedded.Options{
		ListenAddress: "127.0.0.1:0",
		DataDir:       dataDir,
		InitUsername:  "admin",
		Logger:        zap.NewNop(),
	})

	dirInfo, err := os.Stat(dataDir)
	if err != nil {
		t.Fatalf("stat dataDir: %v", err)
	}
	if perm := dirInfo.Mode().Perm(); perm != 0o700 {
		t.Fatalf("dataDir perm = %o, want 0700", perm)
	}

	dbInfo, err := os.Stat(filepath.Join(dataDir, "admin.db"))
	if err != nil {
		t.Fatalf("stat admin.db: %v", err)
	}
	if perm := dbInfo.Mode().Perm(); perm != 0o600 {
		t.Fatalf("admin.db perm = %o, want 0600", perm)
	}

	pwPath := filepath.Join(dataDir, "initial-admin-password.txt")
	pwInfo, err := os.Stat(pwPath)
	if err != nil {
		t.Fatalf("stat initial-admin-password.txt: %v", err)
	}
	if perm := pwInfo.Mode().Perm(); perm != 0o600 {
		t.Fatalf("initial-admin-password.txt perm = %o, want 0600", perm)
	}
	rawPW, err := os.ReadFile(pwPath)
	if err != nil {
		t.Fatalf("read initial-admin-password.txt: %v", err)
	}
	password := strings.TrimSpace(string(rawPW))
	if len(password) < 16 {
		t.Fatalf("generated password len = %d, want >= 16", len(password))
	}

	client := &http.Client{Timeout: 5 * time.Second}
	tok, code, msg := loginToken(t, client, "http://"+inst.Addr(), "admin", password)
	if code != 0 || tok == "" {
		t.Fatalf("login with generated password failed: code=%d msg=%s", code, msg)
	}
}

func TestInstanceAPISyncCasbinAndWS(t *testing.T) {
	dataDir := t.TempDir()
	inst := startTestInstance(t, embedded.Options{
		ListenAddress: "127.0.0.1:0",
		DataDir:       dataDir,
		InitUsername:  "admin",
		InitPassword:  "Secret123!",
		Logger:        zap.NewNop(),
	})

	addr := inst.Addr()
	baseURL := "http://" + addr
	client := &http.Client{Timeout: 5 * time.Second}

	adminToken, code, msg := loginToken(t, client, baseURL, "admin", "Secret123!")
	if code != 0 || adminToken == "" {
		t.Fatalf("admin login failed: code=%d msg=%s", code, msg)
	}

	// Create viewer user (role 890).
	status, regResp := doJSON(t, client, http.MethodPost, baseURL+"/api/user/admin_register", adminToken, map[string]any{
		"userName":     "viewer1",
		"passWord":     "Viewer123!",
		"nickName":     "Viewer One",
		"authorityId":  890,
		"authorityIds": []uint{890},
		"enable":       1,
	})
	if status != http.StatusOK || regResp.Code != 0 {
		t.Fatalf("admin_register failed: status=%d code=%d msg=%s", status, regResp.Code, regResp.Msg)
	}
	viewerToken, code, msg := loginToken(t, client, baseURL, "viewer1", "Viewer123!")
	if code != 0 || viewerToken == "" {
		t.Fatalf("viewer login failed: code=%d msg=%s", code, msg)
	}

	// Verify SyncApi strips /api prefix and skips /health.
	status, syncResp := doJSON(t, client, http.MethodGet, baseURL+"/api/api/syncApi", adminToken, nil)
	if status != http.StatusOK || syncResp.Code != 0 {
		t.Fatalf("syncApi failed: status=%d code=%d msg=%s", status, syncResp.Code, syncResp.Msg)
	}
	var syncData struct {
		NewApis []struct {
			Path string `json:"path"`
		} `json:"newApis"`
		DeleteApis []struct {
			Path string `json:"path"`
		} `json:"deleteApis"`
	}
	if err := json.Unmarshal(syncResp.Data, &syncData); err != nil {
		t.Fatalf("unmarshal syncApi: %v", err)
	}
	for _, a := range append(syncData.NewApis, syncData.DeleteApis...) {
		if strings.HasPrefix(a.Path, "/api/") || a.Path == "/health" {
			t.Fatalf("syncApi leaked unstripped or health path: %q", a.Path)
		}
	}

	// Verify UpdateCasbin immediately invalidates cached RBAC policies.
	status, polResp := doJSON(t, client, http.MethodPost, baseURL+"/api/casbin/getPolicyPathByAuthorityId", adminToken, map[string]any{
		"authorityId": 890,
	})
	if status != http.StatusOK || polResp.Code != 0 {
		t.Fatalf("getPolicyPathByAuthorityId failed: status=%d code=%d", status, polResp.Code)
	}
	var polData struct {
		Paths []struct {
			Path   string `json:"path"`
			Method string `json:"method"`
		} `json:"paths"`
	}
	if err := json.Unmarshal(polResp.Data, &polData); err != nil {
		t.Fatalf("unmarshal policy paths: %v", err)
	}
	filtered := make([]map[string]string, 0, len(polData.Paths))
	for _, p := range polData.Paths {
		if p.Path == "/user/getUserInfo" && p.Method == http.MethodGet {
			continue
		}
		filtered = append(filtered, map[string]string{"path": p.Path, "method": p.Method})
	}
	status, updResp := doJSON(t, client, http.MethodPost, baseURL+"/api/casbin/updateCasbin", adminToken, map[string]any{
		"authorityId": 890,
		"casbinInfos": filtered,
	})
	if status != http.StatusOK || updResp.Code != 0 {
		t.Fatalf("updateCasbin failed: status=%d code=%d msg=%s", status, updResp.Code, updResp.Msg)
	}
	if status, denyResp := doJSON(t, client, http.MethodGet, baseURL+"/api/user/getUserInfo", viewerToken, nil); status != http.StatusOK || denyResp.Code == 0 {
		t.Fatalf("expected immediate Casbin revocation for viewer getUserInfo, got status=%d code=%d", status, denyResp.Code)
	}

	// Verify CreateApi + DeleteApisByIds completes without SQLite MaxOpenConns(1) deadlock.
	status, createResp := doJSON(t, client, http.MethodPost, baseURL+"/api/api/createApi", adminToken, map[string]any{
		"path":        "/dummy/ping",
		"method":      "GET",
		"apiGroup":    "dummy",
		"description": "dummy ping",
	})
	if status != http.StatusOK || createResp.Code != 0 {
		t.Fatalf("createApi failed: status=%d code=%d msg=%s", status, createResp.Code, createResp.Msg)
	}
	status, allResp := doJSON(t, client, http.MethodPost, baseURL+"/api/api/getAllApis", adminToken, map[string]any{})
	if status != http.StatusOK || allResp.Code != 0 {
		t.Fatalf("getAllApis failed: status=%d code=%d", status, allResp.Code)
	}
	var allData struct {
		Apis []struct {
			ID   uint   `json:"ID"`
			Path string `json:"path"`
		} `json:"apis"`
	}
	if err := json.Unmarshal(allResp.Data, &allData); err != nil {
		t.Fatalf("unmarshal getAllApis: %v", err)
	}
	var dummyID uint
	for _, item := range allData.Apis {
		if item.Path == "/dummy/ping" {
			dummyID = item.ID
			break
		}
	}
	if dummyID == 0 {
		t.Fatal("created /dummy/ping API not found")
	}
	status, delResp := doJSON(t, client, http.MethodDelete, baseURL+"/api/api/deleteApisByIds", adminToken, map[string]any{
		"ids": []uint{dummyID},
	})
	if status != http.StatusOK || delResp.Code != 0 {
		t.Fatalf("deleteApisByIds failed: status=%d code=%d msg=%s", status, delResp.Code, delResp.Msg)
	}

	// WebSocket query ?token= must be rejected with 401.
	wsURL := "ws://" + addr + "/api/monitor/ws"
	if conn, resp, err := websocket.DefaultDialer.Dial(wsURL+"?token="+adminToken, nil); err == nil {
		_ = conn.Close()
		t.Fatal("expected WS ?token= query auth to fail")
	} else if resp == nil || resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("WS ?token= status = %v (err=%v), want 401", resp, err)
	}

	// Cross-scheme Origin with cookie WS auth must be rejected with 403.
	cookieReqHeader := http.Header{
		"Cookie": []string{"x-token=" + adminToken},
		"Origin": []string{"https://" + addr},
	}
	if conn, resp, err := websocket.DefaultDialer.Dial(wsURL, cookieReqHeader); err == nil {
		_ = conn.Close()
		t.Fatal("expected cross-scheme cookie WS auth to fail")
	} else if resp == nil || resp.StatusCode != http.StatusForbidden {
		t.Fatalf("cross-scheme cookie WS status = %v (err=%v), want 403", resp, err)
	}

	// Valid WS bearer subprotocol connects, echoes only "bearer", receives sample, and closes cleanly on Stop().
	dialer := websocket.Dialer{
		HandshakeTimeout: 5 * time.Second,
		Subprotocols:     []string{"bearer", adminToken},
	}
	wsConn, wsResp, err := dialer.Dial(wsURL, nil)
	if err != nil {
		statusCode := 0
		if wsResp != nil {
			statusCode = wsResp.StatusCode
		}
		t.Fatalf("WS bearer dial failed: status=%d err=%v", statusCode, err)
	}
	if gotProto := wsConn.Subprotocol(); gotProto != "bearer" {
		_ = wsConn.Close()
		t.Fatalf("WS negotiated subprotocol = %q, want \"bearer\"", gotProto)
	}
	_ = wsConn.SetReadDeadline(time.Now().Add(3 * time.Second))
	var frame map[string]any
	if err := wsConn.ReadJSON(&frame); err != nil {
		_ = wsConn.Close()
		t.Fatalf("WS ReadJSON: %v", err)
	}
	if _, ok := frame["timestampMs"]; !ok {
		_ = wsConn.Close()
		t.Fatalf("unexpected WS sample payload: %v", frame)
	}

	// Blacklisting token invalidates subsequent REST calls.
	if status, blResp := doJSON(t, client, http.MethodPost, baseURL+"/api/jwt/jsonInBlacklist", adminToken, nil); status != http.StatusOK || blResp.Code != 0 {
		_ = wsConn.Close()
		t.Fatalf("jsonInBlacklist failed: status=%d code=%d", status, blResp.Code)
	}
	if status, _ := doJSON(t, client, http.MethodGet, baseURL+"/api/user/getUserInfo", adminToken, nil); status != http.StatusUnauthorized {
		_ = wsConn.Close()
		t.Fatalf("expected 401 after JWT blacklist, got %d", status)
	}

	// Leaving wsConn open, Stop must close it and finish within deadline.
	stopCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := inst.Stop(stopCtx); err != nil {
		_ = wsConn.Close()
		t.Fatalf("inst.Stop with active WS: %v", err)
	}
	_ = wsConn.SetReadDeadline(time.Now().Add(time.Second))
	for {
		if _, _, err := wsConn.ReadMessage(); err != nil {
			if errors.Is(err, os.ErrDeadlineExceeded) {
				_ = wsConn.Close()
				t.Fatalf("WS connection remained open until read deadline after inst.Stop: %v", err)
			}
			break
		}
	}
	_ = wsConn.Close()
}

func TestInstanceExternalWebDirOpenRoot(t *testing.T) {
	dataDir := t.TempDir()
	webDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(webDir, "index.html"), []byte("<html>external-root</html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(webDir, "app.txt"), []byte("static-asset"), 0o644); err != nil {
		t.Fatal(err)
	}

	inst := startTestInstance(t, embedded.Options{
		ListenAddress: "127.0.0.1:0",
		DataDir:       dataDir,
		WebDir:        webDir,
		InitUsername:  "admin",
		InitPassword:  "Secret123!",
		Logger:        zap.NewNop(),
	})

	// Create a symlink inside webDir pointing outside to jwt.secret; os.OpenRoot must refuse to traverse it.
	_ = os.Symlink(filepath.Join(dataDir, "jwt.secret"), filepath.Join(webDir, "leak.txt"))
	secretBytes, err := os.ReadFile(filepath.Join(dataDir, "jwt.secret"))
	if err != nil {
		t.Fatalf("read jwt.secret: %v", err)
	}
	secretStr := strings.TrimSpace(string(secretBytes))

	baseURL := "http://" + inst.Addr()
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(baseURL + "/")
	if err != nil {
		t.Fatalf("GET /: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), "external-root") {
		t.Fatalf("external WebDir GET / = %d %q", resp.StatusCode, string(body))
	}

	rStatic, err := client.Get(baseURL + "/app.txt")
	if err != nil {
		t.Fatalf("GET /app.txt: %v", err)
	}
	bStatic, _ := io.ReadAll(rStatic.Body)
	rStatic.Body.Close()
	if rStatic.StatusCode != http.StatusOK || string(bStatic) != "static-asset" {
		t.Fatalf("GET /app.txt = %d %q", rStatic.StatusCode, string(bStatic))
	}

	// Dotfile & missing asset paths must return 404.
	for _, p := range []string{"/.env", "/assets/missing.js"} {
		r, err := client.Get(baseURL + p)
		if err != nil {
			t.Fatalf("GET %s: %v", p, err)
		}
		r.Body.Close()
		if r.StatusCode != http.StatusNotFound {
			t.Fatalf("GET %s status = %d, want 404", p, r.StatusCode)
		}
	}

	// Symlink escape & parent traversal must never expose outside secrets.
	for _, p := range []string{"/leak.txt", "/../jwt.secret"} {
		r, err := client.Get(baseURL + p)
		if err != nil {
			t.Fatalf("GET %s: %v", p, err)
		}
		b, _ := io.ReadAll(r.Body)
		r.Body.Close()
		if strings.Contains(string(b), secretStr) {
			t.Fatalf("GET %s leaked jwt.secret content", p)
		}
	}
}

