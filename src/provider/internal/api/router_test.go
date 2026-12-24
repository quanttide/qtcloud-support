package api

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"

	"github.com/quanttide/qtcloud-support-provider/internal/store"
	"github.com/quanttide/qtcloud-support-provider/internal/version"
)

// newTestStore 测试用的持久化：file 驱动 + 临时目录，不碰真实桶。
func newTestStore(t *testing.T) store.Store {
	t.Helper()
	st, err := store.New(store.Config{Driver: "file", Path: t.TempDir(), Key: "support.json"})
	if err != nil {
		t.Fatalf("初始化测试 store 失败：%v", err)
	}
	return st
}

func startMockAuth(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /qtcloud-auth/userinfo", func(w http.ResponseWriter, r *http.Request) {
		switch r.Header.Get("Authorization") {
		case "Bearer ok":
			_, _ = w.Write([]byte(`{"sub":"sub-1","username":"zhangsan","nickname":"张三"}`))
		case "Bearer revoked":
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"token_revoked"}`))
		case "Bearer expired":
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"token_expired"}`))
		case "Bearer invalid":
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"invalid_token"}`))
		case "Bearer boom":
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"error":"internal"}`))
		case "Bearer nosub":
			_, _ = w.Write([]byte(`{"username":"ghost"}`))
		default:
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"invalid_token"}`))
		}
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// newTestServer 返回被测 provider 与 mock 身份云的地址。
func newTestServer(t *testing.T) (*httptest.Server, string) {
	t.Helper()
	up := startMockAuth(t)
	auth := identity.New(up.URL + "/qtcloud-auth")
	auth.HTTPClient = &http.Client{Timeout: 15 * time.Second}
	srv := httptest.NewServer(Router(auth, newTestStore(t)))
	t.Cleanup(srv.Close)
	return srv, up.URL
}

type errorBody struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func readError(t *testing.T, resp *http.Response) errorBody {
	t.Helper()
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("读响应体: %v", err)
	}
	var body errorBody
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatalf("错误响应不是 JSON：%v（%s）", err, raw)
	}
	if body.Error.Code == "" || body.Error.Message == "" {
		t.Fatalf("错误响应缺 code 或 message：%s", raw)
	}
	return body
}

func getMe(t *testing.T, srvURL, authorization string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, srvURL+"/me", nil)
	if err != nil {
		t.Fatal(err)
	}
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func TestHealthz(t *testing.T) {
	srv, _ := newTestServer(t)

	resp, err := http.Get(srv.URL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "ok\n" {
		t.Fatalf("body = %q, want %q", body, "ok\n")
	}
}

func TestVersion(t *testing.T) {
	srv, _ := newTestServer(t)

	resp, err := http.Get(srv.URL + "/version")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	var body struct {
		Version string `json:"version"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("解析 body: %v", err)
	}
	if body.Version != version.Version {
		t.Fatalf("version = %q, want %q", body.Version, version.Version)
	}
}

// 不带 Authorization：401 authorization_required，并带 WWW-Authenticate 挑战头。
func TestMeRequiresAuthorization(t *testing.T) {
	srv, _ := newTestServer(t)

	resp := getMe(t, srv.URL, "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", resp.StatusCode)
	}
	if got := resp.Header.Get("WWW-Authenticate"); got != "Bearer" {
		t.Fatalf("WWW-Authenticate = %q, want %q", got, "Bearer")
	}
	body := readError(t, resp)
	if body.Error.Code != identity.CodeAuthorizationRequired {
		t.Fatalf("code = %q, want %q", body.Error.Code, identity.CodeAuthorizationRequired)
	}
}

// 带 Bearer、上游假身份云 200：透传账号信息，响应体含 mock 用户名。
func TestMeProxiesUserinfo(t *testing.T) {
	srv, _ := newTestServer(t)

	resp := getMe(t, srv.URL, "Bearer ok")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"zhangsan"`) {
		t.Fatalf("me body = %.200s", raw)
	}
}

// 失败矩阵：上游 401 按 toolkit 码表映射 401；
// token_revoked → token_revoked、token_expired → token_expired、
// invalid_token → toolkit 无独立码，归入 authorization_required（挑战头仍为 invalid_token）。
func TestMeMapsUpstream401(t *testing.T) {
	srv, _ := newTestServer(t)

	cases := []struct {
		name          string
		authorization string
		wantCode      string
		wantChallenge string
	}{
		{"token_revoked", "Bearer revoked", identity.CodeTokenRevoked, "revoked"},
		{"token_expired", "Bearer expired", identity.CodeTokenExpired, "expired"},
		{"invalid_token", "Bearer invalid", identity.CodeAuthorizationRequired, "invalid"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resp := getMe(t, srv.URL, tc.authorization)
			if resp.StatusCode != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401", resp.StatusCode)
			}
			challenge := resp.Header.Get("WWW-Authenticate")
			if !strings.Contains(challenge, `error="invalid_token"`) || !strings.Contains(challenge, tc.wantChallenge) {
				t.Fatalf("WWW-Authenticate = %q, want invalid_token + %q", challenge, tc.wantChallenge)
			}
			body := readError(t, resp)
			if body.Error.Code != tc.wantCode {
				t.Fatalf("code = %q, want %q", body.Error.Code, tc.wantCode)
			}
		})
	}
}

// 失败矩阵：上游 500、200 但无 sub、上游连接失败一律 502 auth_upstream_unavailable。
func TestMeMapsUpstreamFailuresTo502(t *testing.T) {
	srv, _ := newTestServer(t)

	for _, tc := range []struct {
		name          string
		authorization string
	}{
		{"upstream_500", "Bearer boom"},
		{"200_without_sub", "Bearer nosub"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp := getMe(t, srv.URL, tc.authorization)
			if resp.StatusCode != http.StatusBadGateway {
				t.Fatalf("status = %d, want 502", resp.StatusCode)
			}
			if got := resp.Header.Get("WWW-Authenticate"); got != "" {
				t.Fatalf("502 不该带 WWW-Authenticate：%q", got)
			}
			body := readError(t, resp)
			if body.Error.Code != identity.CodeAuthUpstreamDown {
				t.Fatalf("code = %q, want %q", body.Error.Code, identity.CodeAuthUpstreamDown)
			}
		})
	}

	t.Run("upstream_unreachable", func(t *testing.T) {
		// 起一个服务立刻关掉，拿到一个连接必被拒的地址，不真实等待。
		dead := httptest.NewServer(http.NotFoundHandler())
		deadURL := dead.URL
		dead.Close()

		auth := identity.New(deadURL + "/qtcloud-auth")
		auth.HTTPClient = &http.Client{Timeout: 200 * time.Millisecond}
		provider := httptest.NewServer(Router(auth, newTestStore(t)))
		t.Cleanup(provider.Close)

		resp := getMe(t, provider.URL, "Bearer ok")
		if resp.StatusCode != http.StatusBadGateway {
			t.Fatalf("status = %d, want 502", resp.StatusCode)
		}
		body := readError(t, resp)
		if body.Error.Code != identity.CodeAuthUpstreamDown {
			t.Fatalf("code = %q, want %q", body.Error.Code, identity.CodeAuthUpstreamDown)
		}
	})
}
