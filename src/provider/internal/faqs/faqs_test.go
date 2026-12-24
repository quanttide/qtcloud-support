package faqs

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"

	"github.com/quanttide/qtcloud-support-provider/internal/store"
)

// fixedNow 是测试注入的时钟：published_at 可断言。
var fixedNow = time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)

// startMockAuth 起一个身份云 mock：/userinfo 按 Authorization 判定，
// 与 internal/api/router_test.go 的手法一致。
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
		default:
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"invalid_token"}`))
		}
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

type fixture struct {
	url string
	st  store.Store
	svc *Service
}

// newFixture 用 file 驱动的临时目录 + mock 身份云装配 /faqs 路由。
func newFixture(t *testing.T) *fixture {
	t.Helper()
	up := startMockAuth(t)
	auth := identity.New(up.URL + "/qtcloud-auth")
	auth.HTTPClient = &http.Client{Timeout: 5 * time.Second}

	st, err := store.New(store.Config{Driver: "file", Path: t.TempDir(), Key: "support.json"})
	if err != nil {
		t.Fatalf("构造 file store: %v", err)
	}
	svc := New(st, auth)
	svc.Now = func() time.Time { return fixedNow }

	mux := http.NewServeMux()
	svc.Routes(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return &fixture{url: srv.URL, st: st, svc: svc}
}

// doRequest 发一个请求并读回响应头与完整响应体。
func doRequest(t *testing.T, method, url, authorization, body string) (*http.Response, []byte) {
	t.Helper()
	var rdr io.Reader
	if body != "" {
		rdr = strings.NewReader(body)
	}
	req, err := http.NewRequest(method, url, rdr)
	if err != nil {
		t.Fatalf("构造请求: %v", err)
	}
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("发请求 %s %s: %v", method, url, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("读响应体: %v", err)
	}
	return resp, raw
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("编码请求体: %v", err)
	}
	return string(raw)
}

func decodeFAQ(t *testing.T, raw []byte) FAQ {
	t.Helper()
	var f FAQ
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatalf("响应不是 FAQ JSON：%v（%s）", err, raw)
	}
	return f
}

func decodeList(t *testing.T, raw []byte) []FAQ {
	t.Helper()
	var list []FAQ
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatalf("响应不是 FAQ 数组：%v（%s）", err, raw)
	}
	if list == nil {
		t.Fatalf("列举应返回数组而不是 null：%s", raw)
	}
	return list
}

func errorCode(t *testing.T, raw []byte) string {
	t.Helper()
	var body struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatalf("错误响应不是 JSON：%v（%s）", err, raw)
	}
	if body.Error.Code == "" || body.Error.Message == "" {
		t.Fatalf("错误响应缺 code 或 message：%s", raw)
	}
	return body.Error.Code
}

func sampleCreateBody(t *testing.T, slug string) string {
	t.Helper()
	return mustJSON(t, map[string]any{
		"slug":     slug,
		"question": "代金券怎么用、怎么挣？",
		"answer":   "下单时抵扣；获得路径见当期政策。",
		"conditions": []map[string]string{
			{"when": "券由课题方向发放", "answer": "可在下单时抵扣，不指定对接人。"},
		},
		"basis": "散在渠道的原始问答去重后入档。",
		"sources": []map[string]string{
			{"type": "渠道对话", "ref": "chat-1", "at": "2026-09-01T01:00:00Z"},
		},
	})
}

func revisionBody(t *testing.T) string {
	t.Helper()
	return mustJSON(t, map[string]any{
		"question":   "修订后的问题",
		"answer":     "修订后的答案",
		"conditions": []any{},
		"basis":      "修订依据",
		"sources":    []any{},
	})
}

func ticketPromoteBody(t *testing.T, ref string) string {
	t.Helper()
	return mustJSON(t, map[string]any{
		"sources": []map[string]string{
			{"type": "工单日志", "ref": ref, "at": "2026-09-01T03:00:00Z"},
		},
		"question":   "确认后的问题",
		"answer":     "确认后的答案",
		"basis":      "由工单确认过的日志提炼。",
		"conditions": []map[string]string{{"when": "客户已下单", "answer": "按订单页规则抵扣。"}},
	})
}

func createFAQ(t *testing.T, f *fixture, slug string) FAQ {
	t.Helper()
	resp, raw := doRequest(t, http.MethodPost, f.url+"/faqs", "Bearer ok", sampleCreateBody(t, slug))
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST /faqs status = %d, want 201（%s）", resp.StatusCode, raw)
	}
	return decodeFAQ(t, raw)
}

func publishFAQ(t *testing.T, f *fixture, slug string) FAQ {
	t.Helper()
	resp, raw := doRequest(t, http.MethodPost, f.url+"/faqs/"+slug+"/publish", "Bearer ok", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("publish status = %d, want 200（%s）", resp.StatusCode, raw)
	}
	return decodeFAQ(t, raw)
}

func promoteFAQ(t *testing.T, f *fixture, slug, ref string) FAQ {
	t.Helper()
	resp, raw := doRequest(t, http.MethodPost, f.url+"/faqs/"+slug+"/promote", "Bearer ok", ticketPromoteBody(t, ref))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("promote status = %d, want 200（%s）", resp.StatusCode, raw)
	}
	return decodeFAQ(t, raw)
}

// 快路入档默认未确认、未上架、usage_count=0，对外 GET /faqs 看不到；
// 带令牌 ?include=all 可见全部；单条 GET 读回在位版本。
func TestCreateFastPathDefaultsAndVisibility(t *testing.T) {
	f := newFixture(t)
	const slug = "voucher-how-to-use"

	created := createFAQ(t, f, slug)
	if created.Confidence != ConfidenceUnconfirmed {
		t.Fatalf("confidence = %q, want %q", created.Confidence, ConfidenceUnconfirmed)
	}
	if created.Status != StatusActive {
		t.Fatalf("status = %q, want %q", created.Status, StatusActive)
	}
	if created.Version != 1 {
		t.Fatalf("version = %d, want 1", created.Version)
	}
	if created.Published {
		t.Fatal("新建条目不应已上架")
	}
	if created.PublishedAt != "" {
		t.Fatalf("published_at = %q, want 空", created.PublishedAt)
	}
	if created.UsageCount != 0 {
		t.Fatalf("usage_count = %d, want 0", created.UsageCount)
	}
	if len(created.Conditions) != 1 || len(created.Sources) != 1 {
		t.Fatalf("conditions/sources 未按要求落盘：%+v / %+v", created.Conditions, created.Sources)
	}

	resp, raw := doRequest(t, http.MethodGet, f.url+"/faqs", "", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /faqs status = %d, want 200", resp.StatusCode)
	}
	if list := decodeList(t, raw); len(list) != 0 {
		t.Fatalf("对外 GET /faqs 应看不到未上架条目：%s", raw)
	}

	resp, raw = doRequest(t, http.MethodGet, f.url+"/faqs?include=all", "", "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("无令牌 include=all status = %d, want 401", resp.StatusCode)
	}
	if code := errorCode(t, raw); code != identity.CodeAuthorizationRequired {
		t.Fatalf("code = %q, want %q", code, identity.CodeAuthorizationRequired)
	}

	resp, raw = doRequest(t, http.MethodGet, f.url+"/faqs?include=all", "Bearer ok", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("带令牌 include=all status = %d, want 200", resp.StatusCode)
	}
	list := decodeList(t, raw)
	if len(list) != 1 || list[0].Slug != slug || list[0].Confidence != ConfidenceUnconfirmed {
		t.Fatalf("include=all 应返回全部未确认条目：%s", raw)
	}

	resp, raw = doRequest(t, http.MethodGet, f.url+"/faqs/"+slug, "", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /faqs/{slug} status = %d, want 200", resp.StatusCode)
	}
	if got := decodeFAQ(t, raw); got.Slug != slug || got.Version != 1 {
		t.Fatalf("GET 单条读回不一致：%s", raw)
	}

	resp, raw = doRequest(t, http.MethodGet, f.url+"/faqs/not-there", "", "")
	if resp.StatusCode != http.StatusNotFound || errorCode(t, raw) != "not_found" {
		t.Fatalf("不存在的 slug 应 404 not_found：%d %s", resp.StatusCode, raw)
	}
}

// publish 后对外可见且落 published_at；unpublish 后对外不可见。
func TestPublishUnpublishVisibility(t *testing.T) {
	f := newFixture(t)
	const slug = "voucher-how-to-use"
	createFAQ(t, f, slug)

	published := publishFAQ(t, f, slug)
	if !published.Published {
		t.Fatal("publish 后 published 应为 true")
	}
	if published.PublishedAt != fixedNow.Format(time.RFC3339) {
		t.Fatalf("published_at = %q, want %q", published.PublishedAt, fixedNow.Format(time.RFC3339))
	}

	resp, raw := doRequest(t, http.MethodGet, f.url+"/faqs", "", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /faqs status = %d, want 200", resp.StatusCode)
	}
	list := decodeList(t, raw)
	if len(list) != 1 || list[0].Slug != slug || !list[0].Published {
		t.Fatalf("publish 后对外应可见：%s", raw)
	}

	resp, raw = doRequest(t, http.MethodPost, f.url+"/faqs/"+slug+"/unpublish", "Bearer ok", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("unpublish status = %d, want 200（%s）", resp.StatusCode, raw)
	}
	if got := decodeFAQ(t, raw); got.Published {
		t.Fatal("unpublish 后 published 应为 false")
	}
	_, raw = doRequest(t, http.MethodGet, f.url+"/faqs", "", "")
	if list := decodeList(t, raw); len(list) != 0 {
		t.Fatalf("unpublish 后对外应不可见：%s", raw)
	}

	for _, action := range []string{"publish", "unpublish"} {
		resp, raw := doRequest(t, http.MethodPost, f.url+"/faqs/no-such/"+action, "Bearer ok", "")
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("%s 不存在 slug status = %d, want 404（%s）", action, resp.StatusCode, raw)
		}
	}
}

// 无令牌打所有写口一律 401 authorization_required，带 WWW-Authenticate 头。
func TestWriteRequiresAuth(t *testing.T) {
	f := newFixture(t)
	const slug = "existing"
	createFAQ(t, f, slug)

	endpoints := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{"create", http.MethodPost, "/faqs", sampleCreateBody(t, "new-one")},
		{"update", http.MethodPut, "/faqs/" + slug, revisionBody(t)},
		{"promote", http.MethodPost, "/faqs/" + slug + "/promote", ticketPromoteBody(t, "2026-09-01#1")},
		{"publish", http.MethodPost, "/faqs/" + slug + "/publish", ""},
		{"unpublish", http.MethodPost, "/faqs/" + slug + "/unpublish", ""},
	}
	for _, ep := range endpoints {
		t.Run(ep.name, func(t *testing.T) {
			resp, raw := doRequest(t, ep.method, f.url+ep.path, "", ep.body)
			if resp.StatusCode != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401（%s）", resp.StatusCode, raw)
			}
			if got := resp.Header.Get("WWW-Authenticate"); got != "Bearer" {
				t.Fatalf("WWW-Authenticate = %q, want Bearer", got)
			}
			if code := errorCode(t, raw); code != identity.CodeAuthorizationRequired {
				t.Fatalf("code = %q, want %q", code, identity.CodeAuthorizationRequired)
			}
		})
	}

	// 失效令牌走 toolkit 码表。
	resp, raw := doRequest(t, http.MethodPost, f.url+"/faqs/"+slug+"/publish", "Bearer revoked", "")
	if resp.StatusCode != http.StatusUnauthorized || errorCode(t, raw) != identity.CodeTokenRevoked {
		t.Fatalf("失效令牌应 401 token_revoked：%d %s", resp.StatusCode, raw)
	}

	// 写口都没改动原条目。
	_, raw = doRequest(t, http.MethodGet, f.url+"/faqs/"+slug, "", "")
	got := decodeFAQ(t, raw)
	if got.Version != 1 || got.Published || got.Confidence != ConfidenceUnconfirmed {
		t.Fatalf("未授权写请求不应改到条目：%+v", got)
	}
}

// PUT 后 version+1、旧版落退休文件且状态退位；GET 只吐新版不吐旧版；
// confidence / published / published_at 与 usage_count 不被 PUT 改。
func TestUpdateRetiresOldVersion(t *testing.T) {
	f := newFixture(t)
	const slug = "voucher-how-to-use"
	created := createFAQ(t, f, slug)
	promoted := promoteFAQ(t, f, slug, "2026-09-01#1")
	published := publishFAQ(t, f, slug)

	resp, raw := doRequest(t, http.MethodPut, f.url+"/faqs/"+slug, "Bearer ok", revisionBody(t))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("PUT status = %d, want 200（%s）", resp.StatusCode, raw)
	}
	updated := decodeFAQ(t, raw)
	if updated.Version != 2 {
		t.Fatalf("version = %d, want 2", updated.Version)
	}
	if updated.Status != StatusActive || updated.Slug != slug {
		t.Fatalf("修订后 status/slug 不对：%+v", updated)
	}
	if updated.Question != "修订后的问题" || updated.Answer != "修订后的答案" || updated.Basis != "修订依据" {
		t.Fatalf("修订后正文不对：%+v", updated)
	}
	if updated.Confidence != ConfidenceConfirmed {
		t.Fatalf("PUT 不应改 confidence：%q", updated.Confidence)
	}
	if !updated.Published || updated.PublishedAt != published.PublishedAt {
		t.Fatalf("PUT 不应改 published/published_at：published=%v at=%q want at=%q",
			updated.Published, updated.PublishedAt, published.PublishedAt)
	}
	if updated.Conditions == nil || updated.Sources == nil {
		t.Fatalf("conditions/sources 应为空数组而不是 null：%s", raw)
	}
	if len(updated.Conditions) != 0 || len(updated.Sources) != 0 {
		t.Fatalf("正文应按整份替换：conditions=%v sources=%v", updated.Conditions, updated.Sources)
	}

	// 旧版退位到 faqs/<slug>.retired/<version>.json。
	retiredRaw, found, err := f.st.Get("faqs/" + slug + ".retired/1.json")
	if err != nil {
		t.Fatalf("读旧版对象: %v", err)
	}
	if !found {
		t.Fatal("旧版没有落到 faqs/<slug>.retired/1.json")
	}
	retired := decodeFAQ(t, retiredRaw)
	if retired.Status != StatusRetired || retired.Version != 1 || retired.Question != promoted.Question {
		t.Fatalf("旧版记录不对：%+v", retired)
	}
	if created.Version != 1 {
		t.Fatalf("新建 version = %d, want 1", created.Version)
	}

	// 单条与列举都只出新版；退位旧版不在任何读口出现。
	resp, raw = doRequest(t, http.MethodGet, f.url+"/faqs/"+slug, "", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET 单条 status = %d, want 200", resp.StatusCode)
	}
	got := decodeFAQ(t, raw)
	if got.Version != 2 || got.Question != "修订后的问题" {
		t.Fatalf("GET 单条应只返回新版：%+v", got)
	}

	_, raw = doRequest(t, http.MethodGet, f.url+"/faqs", "", "")
	if list := decodeList(t, raw); len(list) != 1 || list[0].Version != 2 {
		t.Fatalf("对外列举应只出新版：%s", raw)
	}
	_, raw = doRequest(t, http.MethodGet, f.url+"/faqs?include=all", "Bearer ok", "")
	if list := decodeList(t, raw); len(list) != 1 || list[0].Version != 2 {
		t.Fatalf("内部列举也不吐退位旧版：%s", raw)
	}
	// 旧版键不可经单条读口取出（slug 含 / 也不通）。
	resp, _ = doRequest(t, http.MethodGet, f.url+"/faqs/"+slug+".retired/1.json", "", "")
	if resp.StatusCode != http.StatusNotFound && resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("旧版不该可读：status = %d", resp.StatusCode)
	}

	// 再修订一次：version 继续递增，retired/2.json 也落下。
	resp, raw = doRequest(t, http.MethodPut, f.url+"/faqs/"+slug, "Bearer ok", revisionBody(t))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("第二次 PUT status = %d, want 200（%s）", resp.StatusCode, raw)
	}
	if got := decodeFAQ(t, raw); got.Version != 3 {
		t.Fatalf("第二次修订 version = %d, want 3", got.Version)
	}
	if _, found, _ := f.st.Get("faqs/" + slug + ".retired/2.json"); !found {
		t.Fatal("第二次修订没有落下 retired/2.json")
	}

	// PUT 不存在的 slug 返回 404。
	resp, raw = doRequest(t, http.MethodPut, f.url+"/faqs/no-such", "Bearer ok", revisionBody(t))
	if resp.StatusCode != http.StatusNotFound || errorCode(t, raw) != "not_found" {
		t.Fatalf("PUT 不存在 slug 应 404 not_found：%d %s", resp.StatusCode, raw)
	}
}

// promote 缺工单日志来源 400；带工单日志来源后 confidence=已确认，
// 可选字段缺省不动原值。
func TestPromote(t *testing.T) {
	f := newFixture(t)
	const slug = "voucher-how-to-use"
	created := createFAQ(t, f, slug)

	// 缺工单日志来源（只有渠道来源 / 空 sources）一律 400。
	for _, body := range []string{
		mustJSON(t, map[string]any{"sources": []map[string]string{
			{"type": "渠道对话", "ref": "chat-1", "at": "2026-09-01T01:00:00Z"},
		}}),
		mustJSON(t, map[string]any{"sources": []any{}}),
	} {
		resp, raw := doRequest(t, http.MethodPost, f.url+"/faqs/"+slug+"/promote", "Bearer ok", body)
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("缺工单日志来源 status = %d, want 400（%s）", resp.StatusCode, raw)
		}
		if code := errorCode(t, raw); code != "invalid_argument" {
			t.Fatalf("code = %q, want invalid_argument", code)
		}
	}
	_, raw := doRequest(t, http.MethodGet, f.url+"/faqs/"+slug, "", "")
	if got := decodeFAQ(t, raw); got.Confidence != ConfidenceUnconfirmed {
		t.Fatalf("400 后 confidence 不应变化：%q", got.Confidence)
	}

	// 带工单日志来源 + 可选字段覆盖。
	promoted := promoteFAQ(t, f, slug, "2026-09-01#1")
	if promoted.Confidence != ConfidenceConfirmed {
		t.Fatalf("confidence = %q, want %q", promoted.Confidence, ConfidenceConfirmed)
	}
	if promoted.Question != "确认后的问题" || promoted.Answer != "确认后的答案" || promoted.Basis != "由工单确认过的日志提炼。" {
		t.Fatalf("promote 可选字段未生效：%+v", promoted)
	}
	if len(promoted.Conditions) != 1 || promoted.Conditions[0].When != "客户已下单" {
		t.Fatalf("promote 的 conditions 覆盖未生效：%+v", promoted.Conditions)
	}
	foundTicket := false
	for _, src := range promoted.Sources {
		if src.Type == SourceTypeTicketLog && src.Ref == "2026-09-01#1" {
			foundTicket = true
		}
	}
	if !foundTicket {
		t.Fatalf("promote 后 sources 缺工单日志来源：%+v", promoted.Sources)
	}
	if len(promoted.Sources) != 2 {
		t.Fatalf("promote 应保留原来源并追加工单日志来源：len=%d %+v", len(promoted.Sources), promoted.Sources)
	}
	if promoted.Version != created.Version || promoted.Published {
		t.Fatalf("promote 不应改 version/published：version=%d published=%v", promoted.Version, promoted.Published)
	}

	// 未上架仍不进对外口径；上架后可见。
	_, raw = doRequest(t, http.MethodGet, f.url+"/faqs", "", "")
	if list := decodeList(t, raw); len(list) != 0 {
		t.Fatalf("promote 不等于上架，对外仍不可见：%s", raw)
	}
	publishFAQ(t, f, slug)
	_, raw = doRequest(t, http.MethodGet, f.url+"/faqs", "", "")
	if list := decodeList(t, raw); len(list) != 1 || list[0].Confidence != ConfidenceConfirmed {
		t.Fatalf("上架后对外应可见已确认条目：%s", raw)
	}

	// 第二次 promote 只带 sources：question/answer/basis/conditions 不动原值。
	body := mustJSON(t, map[string]any{
		"sources": []map[string]string{
			{"type": "工单日志", "ref": "2026-09-02#1", "at": "2026-09-02T03:00:00Z"},
		},
	})
	resp, raw := doRequest(t, http.MethodPost, f.url+"/faqs/"+slug+"/promote", "Bearer ok", body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("第二次 promote status = %d, want 200（%s）", resp.StatusCode, raw)
	}
	again := decodeFAQ(t, raw)
	if again.Question != "确认后的问题" || again.Answer != "确认后的答案" || again.Basis != "由工单确认过的日志提炼。" {
		t.Fatalf("promote 缺省字段应保留原值：%+v", again)
	}
	if len(again.Conditions) != 1 || again.Conditions[0].When != "客户已下单" {
		t.Fatalf("promote 缺省 conditions 应保留原值：%+v", again.Conditions)
	}
	if len(again.Sources) != 3 {
		t.Fatalf("第二次 promote 应追加来源：%+v", again.Sources)
	}
	if again.Confidence != ConfidenceConfirmed {
		t.Fatalf("confidence = %q, want %q", again.Confidence, ConfidenceConfirmed)
	}

	// promote 不存在的 slug（带合规来源）返回 404。
	resp, raw = doRequest(t, http.MethodPost, f.url+"/faqs/no-such/promote", "Bearer ok", ticketPromoteBody(t, "2026-09-01#1"))
	if resp.StatusCode != http.StatusNotFound || errorCode(t, raw) != "not_found" {
		t.Fatalf("promote 不存在应 404 not_found：%d %s", resp.StatusCode, raw)
	}
}

// 同名 slug 仍在位再新建 → 409；slug 格式非法与缺字段 → 400。
func TestCreateConflictAndValidation(t *testing.T) {
	f := newFixture(t)
	const slug = "voucher-how-to-use"
	createFAQ(t, f, slug)

	resp, raw := doRequest(t, http.MethodPost, f.url+"/faqs", "Bearer ok", sampleCreateBody(t, slug))
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("同名新建 status = %d, want 409（%s）", resp.StatusCode, raw)
	}
	if code := errorCode(t, raw); code != "conflict" {
		t.Fatalf("code = %q, want conflict", code)
	}

	badSlugs := []string{"", "Voucher", "-abc", "abc_def", "abc def", "a/b", "中文", "a.b"}
	for i, s := range badSlugs {
		t.Run(fmt.Sprintf("case%d_slug=%q", i, s), func(t *testing.T) {
			resp, raw := doRequest(t, http.MethodPost, f.url+"/faqs", "Bearer ok", sampleCreateBody(t, s))
			if resp.StatusCode != http.StatusBadRequest {
				t.Fatalf("非法 slug status = %d, want 400（%s）", resp.StatusCode, raw)
			}
			if code := errorCode(t, raw); code != "invalid_argument" {
				t.Fatalf("code = %q, want invalid_argument", code)
			}
		})
	}

	badBodies := map[string]string{
		"缺 question": mustJSON(t, map[string]any{
			"slug": "missing-question", "answer": "答",
		}),
		"缺 answer": mustJSON(t, map[string]any{
			"slug": "missing-answer", "question": "问",
		}),
		"条件缺 answer": mustJSON(t, map[string]any{
			"slug": "bad-condition", "question": "问", "answer": "答",
			"conditions": []map[string]string{{"when": "某条件"}},
		}),
		"来源缺 ref": mustJSON(t, map[string]any{
			"slug": "bad-source", "question": "问", "answer": "答",
			"sources": []map[string]string{{"type": "渠道对话"}},
		}),
		"未知字段 usage_count": mustJSON(t, map[string]any{
			"slug": "extra-usage", "question": "问", "answer": "答", "usage_count": 99,
		}),
		"非法 JSON": `{"slug":"x",`,
	}
	for name, body := range badBodies {
		t.Run(name, func(t *testing.T) {
			resp, raw := doRequest(t, http.MethodPost, f.url+"/faqs", "Bearer ok", body)
			if resp.StatusCode != http.StatusBadRequest || errorCode(t, raw) != "invalid_argument" {
				t.Fatalf("status = %d, raw=%s, want 400 invalid_argument", resp.StatusCode, raw)
			}
		})
	}

	// 路径上的非法 slug 同样 400；PUT 无法用 usage_count 改计数器。
	resp, raw = doRequest(t, http.MethodPut, f.url+"/faqs/"+slug, "Bearer ok", mustJSON(t, map[string]any{
		"question": "问", "answer": "答", "usage_count": 99,
	}))
	if resp.StatusCode != http.StatusBadRequest || errorCode(t, raw) != "invalid_argument" {
		t.Fatalf("PUT 写 usage_count 应 400：%d %s", resp.StatusCode, raw)
	}
	resp, raw = doRequest(t, http.MethodPut, f.url+"/faqs/Bad", "Bearer ok", revisionBody(t))
	if resp.StatusCode != http.StatusBadRequest || errorCode(t, raw) != "invalid_argument" {
		t.Fatalf("PUT 非法 slug 应 400：%d %s", resp.StatusCode, raw)
	}
	resp, raw = doRequest(t, http.MethodGet, f.url+"/faqs/Bad", "", "")
	if resp.StatusCode != http.StatusBadRequest || errorCode(t, raw) != "invalid_argument" {
		t.Fatalf("GET 非法 slug 应 400：%d %s", resp.StatusCode, raw)
	}
}

// usage_count 只读：没有 POST /faqs/{slug}/usage 路由；任何写入口都不能改它。
func TestUsageCountReadOnly(t *testing.T) {
	f := newFixture(t)
	const slug = "voucher-how-to-use"
	createFAQ(t, f, slug)
	publishFAQ(t, f, slug)

	resp, _ := doRequest(t, http.MethodPost, f.url+"/faqs/"+slug+"/usage", "Bearer ok", "")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("usage 写路由不应存在：status = %d, want 404", resp.StatusCode)
	}

	// 落盘对象里的 usage_count 仍为 0，且没有任何写口能改动它。
	raw, found, err := f.st.Get("faqs/" + slug + ".json")
	if err != nil || !found {
		t.Fatalf("读在位对象: found=%v err=%v", found, err)
	}
	if got := decodeFAQ(t, raw); got.UsageCount != 0 {
		t.Fatalf("usage_count = %d, want 0", got.UsageCount)
	}
}

// 列举排序稳定（按 slug 字典序），对外只出已上架，带令牌 include=all 出全部。
func TestListFilteringAndOrder(t *testing.T) {
	f := newFixture(t)
	createFAQ(t, f, "beta-topic")
	createFAQ(t, f, "alpha-topic")
	publishFAQ(t, f, "alpha-topic")

	_, raw := doRequest(t, http.MethodGet, f.url+"/faqs", "", "")
	list := decodeList(t, raw)
	if len(list) != 1 || list[0].Slug != "alpha-topic" {
		t.Fatalf("对外列举应只出已上架的 alpha-topic：%s", raw)
	}

	_, raw = doRequest(t, http.MethodGet, f.url+"/faqs?include=all", "Bearer ok", "")
	list = decodeList(t, raw)
	if len(list) != 2 || list[0].Slug != "alpha-topic" || list[1].Slug != "beta-topic" {
		t.Fatalf("include=all 应按 slug 排序返回全部：%s", raw)
	}

	resp, raw := doRequest(t, http.MethodGet, f.url+"/faqs?include=weird", "Bearer ok", "")
	if resp.StatusCode != http.StatusBadRequest || errorCode(t, raw) != "invalid_argument" {
		t.Fatalf("非法 include 参数应 400：%d %s", resp.StatusCode, raw)
	}
}
