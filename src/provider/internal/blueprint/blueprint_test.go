package blueprint

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"

	"github.com/quanttide/qtcloud-support-provider/internal/store"
)

// startMockAuth 起一个身份云 mock：/userinfo 按 Authorization 判定。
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
		default:
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"invalid_token"}`))
		}
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// newTestEnv 组装 file 驱动的 store + mock 身份云 + 挂好 Routes 的 provider。
func newTestEnv(t *testing.T) (*httptest.Server, store.Store) {
	t.Helper()
	st, err := store.New(store.Config{Driver: "file", Path: t.TempDir()})
	if err != nil {
		t.Fatalf("建 file store: %v", err)
	}
	up := startMockAuth(t)
	auth := identity.New(up.URL + "/qtcloud-auth")
	auth.HTTPClient = &http.Client{Timeout: 5 * time.Second}

	svc := New(st, auth)
	mux := http.NewServeMux()
	svc.Routes(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, st
}

// do 发请求并读回状态码、响应头与响应体。
func do(t *testing.T, method, url, authorization string, body any) (int, http.Header, []byte) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("编码请求体: %v", err)
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		t.Fatalf("构造请求: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("读响应体: %v", err)
	}
	return resp.StatusCode, resp.Header, raw
}

func mustDecode[T any](t *testing.T, raw []byte) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("解析响应失败：%v（%s）", err, raw)
	}
	return v
}

type errorBody struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func assertError(t *testing.T, status int, raw []byte, wantStatus int, wantCode string) {
	t.Helper()
	if status != wantStatus {
		t.Fatalf("status = %d, want %d（%s）", status, wantStatus, raw)
	}
	body := mustDecode[errorBody](t, raw)
	if body.Error.Code != wantCode {
		t.Fatalf("code = %q, want %q（%s）", body.Error.Code, wantCode, raw)
	}
	if body.Error.Message == "" {
		t.Fatalf("错误响应缺 message：%s", raw)
	}
}

func putFAQ(t *testing.T, st store.Store, slug string, obj map[string]any) {
	t.Helper()
	raw, err := json.Marshal(obj)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Put("faqs/"+slug+".json", raw); err != nil {
		t.Fatal(err)
	}
}

func mustCreate(t *testing.T, method, url string, body any, wantStatus int) []byte {
	t.Helper()
	status, _, raw := do(t, method, url, "Bearer ok", body)
	if status != wantStatus {
		t.Fatalf("%s %s: status = %d, want %d（%s）", method, url, status, wantStatus, raw)
	}
	return raw
}

func gapIDs(gaps []Gap) []string {
	out := make([]string, 0, len(gaps))
	for _, g := range gaps {
		out = append(out, g.ID)
	}
	return out
}

func containsString(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}

// 无蓝图时：GET /blueprint 返回空阶段/空节点/四条泳道，不报错、不吐 null 数组。
func TestEmptyBlueprint(t *testing.T) {
	srv, _ := newTestEnv(t)

	status, _, raw := do(t, http.MethodGet, srv.URL+"/blueprint", "", nil)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200（%s）", status, raw)
	}
	view := mustDecode[BlueprintView](t, raw)
	if view.View != "service" {
		t.Fatalf("view = %q, want service", view.View)
	}
	if len(view.Stages) != 0 || len(view.Nodes) != 0 || len(view.Relations) != 0 || len(view.Gaps) != 0 {
		t.Fatalf("空蓝图应全部为空：%s", raw)
	}
	if len(view.Lanes) != 4 {
		t.Fatalf("lanes = %v, want 四条", view.Lanes)
	}
	for _, sub := range []string{`"stages":[]`, `"nodes":[]`, `"relations":[]`, `"gaps":[]`} {
		if !strings.Contains(string(raw), sub) {
			t.Fatalf("空数组应序列化为 []，缺 %s：%s", sub, raw)
		}
	}

	status, _, raw = do(t, http.MethodGet, srv.URL+"/blueprint/missing", "", nil)
	if status != http.StatusOK {
		t.Fatalf("missing status = %d, want 200", status)
	}
	missing := mustDecode[MissingView](t, raw)
	if len(missing.Gaps) != 0 {
		t.Fatalf("空缺口清单应为空：%s", raw)
	}
	if !strings.Contains(string(raw), `"gaps":[]`) {
		t.Fatalf("空缺口应为 []：%s", raw)
	}

	status, _, raw = do(t, http.MethodGet, srv.URL+"/blueprint/stages/use", "", nil)
	assertError(t, status, raw, http.StatusNotFound, "not_found")

	status, _, raw = do(t, http.MethodGet, srv.URL+"/blueprint/nodes/use/voucher", "", nil)
	assertError(t, status, raw, http.StatusNotFound, "not_found")
}

// 主链：建阶段 → 建节点 → 挂 FAQ → 读面聚合；对外只吐在位且已上架的 FAQ，带令牌不过滤。
func TestBlueprintAggregationAndVisibility(t *testing.T) {
	srv, st := newTestEnv(t)

	mustCreate(t, http.MethodPost, srv.URL+"/blueprint/stages", map[string]any{
		"stage": "use", "title": "使用", "order": 1,
	}, http.StatusCreated)
	mustCreate(t, http.MethodPost, srv.URL+"/blueprint/stages", map[string]any{
		"stage": "deploy", "title": "部署", "order": 2,
	}, http.StatusCreated)

	mustCreate(t, http.MethodPost, srv.URL+"/blueprint/nodes", map[string]any{
		"node": "use/voucher", "stage": "use", "lane": "backstage", "links": []string{"voucher-how-to-use"},
	}, http.StatusCreated)

	putFAQ(t, st, "voucher-how-to-use", map[string]any{
		"slug":        "voucher-how-to-use",
		"question":    "代金券怎么用、怎么挣？",
		"answer":      "下单时抵扣。",
		"confidence":  "已确认",
		"status":      "在位",
		"published":   true,
		"usage_count": 12,
		"sources": []map[string]any{
			{"type": "工单日志", "ref": "2026-09-01#1", "at": "2026-09-01T03:00:00Z"},
			{"type": "工单日志", "ref": "2026-09-02#2", "at": "2026-09-02T03:00:00Z"},
			{"type": "其他", "ref": "ignore-me", "at": "2026-09-02T03:00:00Z"},
		},
	})
	putFAQ(t, st, "hidden-faq", map[string]any{
		"slug": "hidden-faq", "question": "未上架问题", "confidence": "未确认",
		"status": "在位", "published": false, "usage_count": 3,
	})
	putFAQ(t, st, "legacy-faq", map[string]any{
		"slug": "legacy-faq", "question": "缺 published 的旧对象", "confidence": "已确认",
		"status": "在位", "usage_count": 7,
	})

	// 挂载另外两条（未上架 / 缺 published）。
	raw := mustCreate(t, http.MethodPost, srv.URL+"/blueprint/nodes/use/voucher/link", map[string]any{"slug": "hidden-faq"}, http.StatusOK)
	node := mustDecode[Node](t, raw)
	if len(node.Links) != 2 {
		t.Fatalf("挂载后 links = %v, want 2 条", node.Links)
	}
	mustCreate(t, http.MethodPost, srv.URL+"/blueprint/nodes/use/voucher/link", map[string]any{"slug": "legacy-faq"}, http.StatusOK)

	// 对外（无令牌）：只吐在位且已上架的那一条。
	status, _, raw := do(t, http.MethodGet, srv.URL+"/blueprint", "", nil)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200", status)
	}
	view := mustDecode[BlueprintView](t, raw)
	if len(view.Nodes) != 1 || view.Nodes[0].Node != "use/voucher" {
		t.Fatalf("nodes = %+v, want use/voucher", view.Nodes)
	}
	nv := view.Nodes[0]
	if len(nv.FAQs) != 1 || nv.FAQs[0].Slug != "voucher-how-to-use" {
		t.Fatalf("对外 faqs = %+v, want 只有 voucher-how-to-use", nv.FAQs)
	}
	if nv.FAQs[0].Question != "代金券怎么用、怎么挣？" || nv.FAQs[0].Confidence != "已确认" || nv.FAQs[0].UsageCount != 12 {
		t.Fatalf("faq 聚合字段不对：%+v", nv.FAQs[0])
	}
	if len(nv.Tickets) != 2 || nv.Tickets[0] != "2026-09-01#1" || nv.Tickets[1] != "2026-09-02#2" {
		t.Fatalf("tickets = %v, want [2026-09-01#1 2026-09-02#2]", nv.Tickets)
	}
	if strings.Contains(string(raw), `"slug":"hidden-faq"`) || strings.Contains(string(raw), `"slug":"legacy-faq"`) {
		t.Fatalf("对外响应泄漏了未上架 FAQ：%s", raw)
	}
	if strings.Contains(string(raw), "未上架问题") || strings.Contains(string(raw), "缺 published 的旧对象") {
		t.Fatalf("对外响应泄漏了未上架 FAQ 正文：%s", raw)
	}

	// 带令牌（内部视角）：不过滤，三条都出。
	status, _, raw = do(t, http.MethodGet, srv.URL+"/blueprint", "Bearer ok", nil)
	if status != http.StatusOK {
		t.Fatalf("带令牌 status = %d, want 200", status)
	}
	view = mustDecode[BlueprintView](t, raw)
	if len(view.Nodes[0].FAQs) != 3 {
		t.Fatalf("内部视角 faqs = %+v, want 3 条", view.Nodes[0].FAQs)
	}

	// 单节点读口（node 含 `/` 的尾部通配路由）。
	status, _, raw = do(t, http.MethodGet, srv.URL+"/blueprint/nodes/use/voucher", "", nil)
	if status != http.StatusOK {
		t.Fatalf("节点读 status = %d, want 200（%s）", status, raw)
	}
	nodeView := mustDecode[NodeView](t, raw)
	if nodeView.Node != "use/voucher" || nodeView.Stage != "use" || nodeView.Lane != "backstage" {
		t.Fatalf("节点坐标不对：%+v", nodeView)
	}
	if len(nodeView.FAQs) != 1 || len(nodeView.Tickets) != 2 {
		t.Fatalf("节点聚合不对：%+v", nodeView)
	}

	// 单阶段切片：四泳道 + 挂载 FAQ + 关联工单量。
	status, _, raw = do(t, http.MethodGet, srv.URL+"/blueprint/stages/use", "", nil)
	if status != http.StatusOK {
		t.Fatalf("阶段切片 status = %d, want 200（%s）", status, raw)
	}
	slice := mustDecode[StageSlice](t, raw)
	if slice.Stage.Stage != "use" || slice.Stage.Title != "使用" {
		t.Fatalf("阶段切片 stage = %+v", slice.Stage)
	}
	for _, lane := range []string{"customer", "frontstage", "backstage", "support"} {
		if _, ok := slice.ByLane[lane]; !ok {
			t.Fatalf("阶段切片缺泳道 %s：%+v", lane, slice.ByLane)
		}
	}
	if len(slice.ByLane["backstage"]) != 1 || len(slice.ByLane["customer"]) != 0 {
		t.Fatalf("泳道分桶不对：%+v", slice.ByLane)
	}
	if len(slice.FAQs) != 1 || len(slice.Tickets) != 2 || slice.TicketCount != 2 {
		t.Fatalf("阶段切片聚合不对：faqs=%v tickets=%v count=%d", slice.FAQs, slice.Tickets, slice.TicketCount)
	}

	// 过滤：view=journey 只见可见线上，该节点在 backstage → 不出。
	status, _, raw = do(t, http.MethodGet, srv.URL+"/blueprint?view=journey", "", nil)
	if status != http.StatusOK {
		t.Fatalf("journey status = %d", status)
	}
	view = mustDecode[BlueprintView](t, raw)
	if len(view.Nodes) != 0 || len(view.Gaps) != 0 {
		t.Fatalf("journey 视图应无后台节点与缺口：%s", raw)
	}
	view = mustDecode[BlueprintView](t, mustStatus200(t, srv.URL+"/blueprint?view=service", "", nil))
	if len(view.Nodes) != 1 {
		t.Fatalf("service 视图 nodes = %d, want 1", len(view.Nodes))
	}
	view = mustDecode[BlueprintView](t, mustStatus200(t, srv.URL+"/blueprint?stage=deploy", "", nil))
	if len(view.Stages) != 1 || view.Stages[0].Stage != "deploy" || len(view.Nodes) != 0 {
		t.Fatalf("stage 过滤不对：%s", mustStatus200(t, srv.URL+"/blueprint?stage=deploy", "", nil))
	}
	status, _, raw = do(t, http.MethodGet, srv.URL+"/blueprint?lane=bogus", "", nil)
	assertError(t, status, raw, http.StatusBadRequest, "invalid_argument")
	status, _, raw = do(t, http.MethodGet, srv.URL+"/blueprint?view=bogus", "", nil)
	assertError(t, status, raw, http.StatusBadRequest, "invalid_argument")
}

func mustStatus200(t *testing.T, url, authorization string, body any) []byte {
	t.Helper()
	status, _, raw := do(t, http.MethodGet, url, authorization, body)
	if status != http.StatusOK {
		t.Fatalf("GET %s: status = %d, want 200（%s）", url, status, raw)
	}
	return raw
}

// 节点泳道与挂载规则：lane 枚举越界 400；FAQ 只许挂 frontstage / backstage。
func TestNodeLaneAndLinkRules(t *testing.T) {
	srv, _ := newTestEnv(t)

	mustCreate(t, http.MethodPost, srv.URL+"/blueprint/stages", map[string]any{
		"stage": "use", "title": "使用", "order": 1,
	}, http.StatusCreated)

	cases := []struct {
		name string
		body map[string]any
	}{
		{"customer_with_links", map[string]any{
			"node": "use/buy", "stage": "use", "lane": "customer", "links": []string{"voucher-how-to-use"},
		}},
		{"support_with_links", map[string]any{
			"node": "use/ops", "stage": "use", "lane": "support", "links": []string{"voucher-how-to-use"},
		}},
		{"lane_unknown", map[string]any{
			"node": "use/odd", "stage": "use", "lane": "somewhere",
		}},
		{"node_shape", map[string]any{
			"node": "Use/Voucher", "stage": "Use", "lane": "backstage",
		}},
		{"stage_mismatch", map[string]any{
			"node": "use/voucher", "stage": "deploy", "lane": "backstage",
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status, _, raw := do(t, http.MethodPost, srv.URL+"/blueprint/nodes", "Bearer ok", tc.body)
			assertError(t, status, raw, http.StatusBadRequest, "invalid_argument")
		})
	}

	raw := mustCreate(t, http.MethodPost, srv.URL+"/blueprint/nodes", map[string]any{
		"node": "use/voucher", "stage": "use", "lane": "frontstage",
		"links": []string{"voucher-how-to-use", "voucher-how-to-use"},
	}, http.StatusCreated)
	node := mustDecode[Node](t, raw)
	if len(node.Links) != 1 {
		t.Fatalf("重复 slug 应去重：%v", node.Links)
	}

	// 往 customer / support 的既有节点挂 slug → 400。
	for _, lane := range []string{"customer", "support"} {
		nodeID := "use/" + lane + "-node"
		mustCreate(t, http.MethodPost, srv.URL+"/blueprint/nodes", map[string]any{
			"node": nodeID, "stage": "use", "lane": lane,
		}, http.StatusCreated)
		status, _, raw := do(t, http.MethodPost, srv.URL+"/blueprint/nodes/"+nodeID+"/link", "Bearer ok", map[string]any{"slug": "voucher-how-to-use"})
		assertError(t, status, raw, http.StatusBadRequest, "invalid_argument")
	}

	// 挂到 frontstage 成功。
	raw = mustCreate(t, http.MethodPost, srv.URL+"/blueprint/nodes/use/voucher/link", map[string]any{"slug": "another-faq"}, http.StatusOK)
	node = mustDecode[Node](t, raw)
	if len(node.Links) != 2 {
		t.Fatalf("挂载后 links = %v, want 2 条", node.Links)
	}

	// 同节点重复建 409。
	status, _, raw := do(t, http.MethodPost, srv.URL+"/blueprint/nodes", "Bearer ok", map[string]any{
		"node": "use/voucher", "stage": "use", "lane": "frontstage",
	})
	assertError(t, status, raw, http.StatusConflict, "conflict")

	// PUT：把带挂载的节点改到 customer 泳道 → 400；改回 backstage 成功；清空 links 后可改到 customer。
	status, _, raw = do(t, http.MethodPut, srv.URL+"/blueprint/nodes/use/voucher", "Bearer ok", map[string]any{
		"lane": "customer",
	})
	assertError(t, status, raw, http.StatusBadRequest, "invalid_argument")
	raw = mustCreate(t, http.MethodPut, srv.URL+"/blueprint/nodes/use/voucher", map[string]any{"lane": "backstage"}, http.StatusOK)
	if mustDecode[Node](t, raw).Lane != "backstage" {
		t.Fatalf("PUT 后 lane 未变：%s", raw)
	}
	raw = mustCreate(t, http.MethodPut, srv.URL+"/blueprint/nodes/use/voucher", map[string]any{"links": []string{}}, http.StatusOK)
	if len(mustDecode[Node](t, raw).Links) != 0 {
		t.Fatalf("PUT links=[] 应清空挂载：%s", raw)
	}
	mustCreate(t, http.MethodPut, srv.URL+"/blueprint/nodes/use/voucher", map[string]any{"lane": "customer"}, http.StatusOK)

	// 解挂：节点现在在 customer 泳道→挂载 400；改成 backstage 再挂，再 DELETE /link/{slug}。
	status, _, raw = do(t, http.MethodPost, srv.URL+"/blueprint/nodes/use/voucher/link", "Bearer ok", map[string]any{"slug": "voucher-how-to-use"})
	assertError(t, status, raw, http.StatusBadRequest, "invalid_argument")
	mustCreate(t, http.MethodPut, srv.URL+"/blueprint/nodes/use/voucher", map[string]any{"lane": "backstage"}, http.StatusOK)
	mustCreate(t, http.MethodPost, srv.URL+"/blueprint/nodes/use/voucher/link", map[string]any{"slug": "voucher-how-to-use"}, http.StatusOK)
	raw = mustCreate(t, http.MethodDelete, srv.URL+"/blueprint/nodes/use/voucher/link/voucher-how-to-use", nil, http.StatusOK)
	if len(mustDecode[Node](t, raw).Links) != 0 {
		t.Fatalf("解挂后 links 应为空：%s", raw)
	}

	// 删节点：204，再删 404；PUT 不存在 404。
	status, _, raw = do(t, http.MethodDelete, srv.URL+"/blueprint/nodes/use/voucher", "Bearer ok", nil)
	if status != http.StatusNoContent {
		t.Fatalf("DELETE node status = %d, want 204（%s）", status, raw)
	}
	status, _, raw = do(t, http.MethodGet, srv.URL+"/blueprint/nodes/use/voucher", "", nil)
	assertError(t, status, raw, http.StatusNotFound, "not_found")
	status, _, raw = do(t, http.MethodDelete, srv.URL+"/blueprint/nodes/use/voucher", "Bearer ok", nil)
	assertError(t, status, raw, http.StatusNotFound, "not_found")
	status, _, raw = do(t, http.MethodPut, srv.URL+"/blueprint/nodes/use/ghost", "Bearer ok", map[string]any{"lane": "backstage"})
	assertError(t, status, raw, http.StatusNotFound, "not_found")
}

// 阶段维护：建 / 改 / 调序（order 保持唯一 1..n）。
func TestStageMoveAndUpdate(t *testing.T) {
	srv, _ := newTestEnv(t)

	for i, id := range []string{"a", "b", "c"} {
		mustCreate(t, http.MethodPost, srv.URL+"/blueprint/stages", map[string]any{
			"stage": id, "title": strings.ToUpper(id), "order": i + 1,
		}, http.StatusCreated)
	}
	// 调序：c 挪到第 1 位。
	raw := mustCreate(t, http.MethodPost, srv.URL+"/blueprint/stages/c/move", map[string]any{"order": 1}, http.StatusOK)
	if st := mustDecode[Stage](t, raw); st.Order != 1 {
		t.Fatalf("move 后 c.order = %d, want 1", st.Order)
	}
	view := mustDecode[BlueprintView](t, mustStatus200(t, srv.URL+"/blueprint", "", nil))
	want := []string{"c", "a", "b"}
	if len(view.Stages) != 3 {
		t.Fatalf("stages = %+v", view.Stages)
	}
	for i, st := range view.Stages {
		if st.Stage != want[i] || st.Order != i+1 {
			t.Fatalf("stages[%d] = %+v, want %s order %d", i, st, want[i], i+1)
		}
	}
	// 越界位置收到末尾。
	mustCreate(t, http.MethodPost, srv.URL+"/blueprint/stages/a/move", map[string]any{"order": 99}, http.StatusOK)
	view = mustDecode[BlueprintView](t, mustStatus200(t, srv.URL+"/blueprint", "", nil))
	want = []string{"c", "b", "a"}
	for i, st := range view.Stages {
		if st.Stage != want[i] || st.Order != i+1 {
			t.Fatalf("stages[%d] = %+v, want %s order %d", i, st, want[i], i+1)
		}
	}
	// 改标题。
	raw = mustCreate(t, http.MethodPut, srv.URL+"/blueprint/stages/b", map[string]any{"title": "新标题"}, http.StatusOK)
	if st := mustDecode[Stage](t, raw); st.Title != "新标题" || st.Stage != "b" {
		t.Fatalf("PUT stage = %+v", st)
	}
	// 重复建 409；改/移不存在 404；非法 order 400。
	status, _, raw := do(t, http.MethodPost, srv.URL+"/blueprint/stages", "Bearer ok", map[string]any{
		"stage": "a", "title": "重复", "order": 1,
	})
	assertError(t, status, raw, http.StatusConflict, "conflict")
	status, _, raw = do(t, http.MethodPut, srv.URL+"/blueprint/stages/ghost", "Bearer ok", map[string]any{"title": "x"})
	assertError(t, status, raw, http.StatusNotFound, "not_found")
	status, _, raw = do(t, http.MethodPost, srv.URL+"/blueprint/stages/ghost/move", "Bearer ok", map[string]any{"order": 1})
	assertError(t, status, raw, http.StatusNotFound, "not_found")
	status, _, raw = do(t, http.MethodPost, srv.URL+"/blueprint/stages/a/move", "Bearer ok", map[string]any{"order": 0})
	assertError(t, status, raw, http.StatusBadRequest, "invalid_argument")
	status, _, raw = do(t, http.MethodPost, srv.URL+"/blueprint/stages", "Bearer ok", map[string]any{
		"stage": "Bad_Stage", "title": "x", "order": 1,
	})
	assertError(t, status, raw, http.StatusBadRequest, "invalid_argument")
}

// 关系：服务端发号 rel-<序号>、类型枚举、删除 404 口径。
func TestRelations(t *testing.T) {
	srv, _ := newTestEnv(t)

	mustCreate(t, http.MethodPost, srv.URL+"/blueprint/stages", map[string]any{
		"stage": "use", "title": "使用", "order": 1,
	}, http.StatusCreated)
	mustCreate(t, http.MethodPost, srv.URL+"/blueprint/nodes", map[string]any{
		"node": "use/voucher", "stage": "use", "lane": "backstage",
	}, http.StatusCreated)

	raw := mustCreate(t, http.MethodPost, srv.URL+"/blueprint/relations", map[string]any{
		"type": "sequence", "from": "use", "to": "use/voucher",
	}, http.StatusCreated)
	rel := mustDecode[Relation](t, raw)
	if rel.ID != "rel-1" || rel.Type != "sequence" {
		t.Fatalf("relation = %+v, want rel-1 sequence", rel)
	}
	raw = mustCreate(t, http.MethodPost, srv.URL+"/blueprint/relations", map[string]any{
		"type": "hierarchy", "from": "use/voucher", "to": "use/voucher",
	}, http.StatusCreated)
	if rel2 := mustDecode[Relation](t, raw); rel2.ID != "rel-2" {
		t.Fatalf("第二个关系 id = %q, want rel-2", rel2.ID)
	}

	status, _, raw := do(t, http.MethodPost, srv.URL+"/blueprint/relations", "Bearer ok", map[string]any{
		"type": "foo", "from": "use", "to": "use/voucher",
	})
	assertError(t, status, raw, http.StatusBadRequest, "invalid_argument")
	status, _, raw = do(t, http.MethodPost, srv.URL+"/blueprint/relations", "Bearer ok", map[string]any{
		"type": "sequence", "from": "use", "to": "",
	})
	assertError(t, status, raw, http.StatusBadRequest, "invalid_argument")

	view := mustDecode[BlueprintView](t, mustStatus200(t, srv.URL+"/blueprint", "", nil))
	if len(view.Relations) != 2 {
		t.Fatalf("relations = %+v, want 2", view.Relations)
	}
	// stage 过滤保留与 use 相关的边。
	view = mustDecode[BlueprintView](t, mustStatus200(t, srv.URL+"/blueprint?stage=use", "", nil))
	if len(view.Relations) != 2 {
		t.Fatalf("stage=use relations = %+v, want 2", view.Relations)
	}

	status, _, raw = do(t, http.MethodDelete, srv.URL+"/blueprint/relations/rel-1", "Bearer ok", nil)
	if status != http.StatusNoContent {
		t.Fatalf("DELETE relation status = %d, want 204", status)
	}
	view = mustDecode[BlueprintView](t, mustStatus200(t, srv.URL+"/blueprint", "", nil))
	if len(view.Relations) != 1 || view.Relations[0].ID != "rel-2" {
		t.Fatalf("删后 relations = %+v, want 只剩 rel-2", view.Relations)
	}
	status, _, raw = do(t, http.MethodDelete, srv.URL+"/blueprint/relations/rel-1", "Bearer ok", nil)
	assertError(t, status, raw, http.StatusNotFound, "not_found")
}

// 缺口：发号、missing 清单与 lane 过滤、resolve / reopen 状态流转。
func TestGapLifecycle(t *testing.T) {
	srv, _ := newTestEnv(t)

	mustCreate(t, http.MethodPost, srv.URL+"/blueprint/stages", map[string]any{
		"stage": "use", "title": "使用", "order": 1,
	}, http.StatusCreated)
	mustCreate(t, http.MethodPost, srv.URL+"/blueprint/nodes", map[string]any{
		"node": "use/invoice", "stage": "use", "lane": "support",
	}, http.StatusCreated)

	raw := mustCreate(t, http.MethodPost, srv.URL+"/blueprint/gaps", map[string]any{
		"node": "use/invoice", "lane": "support", "kind": "知识", "question": "发票怎么开？",
	}, http.StatusCreated)
	g1 := mustDecode[Gap](t, raw)
	if g1.ID != "gap-1" || g1.Status != "open" || g1.Kind != "知识" || g1.Lane != "support" {
		t.Fatalf("gap = %+v", g1)
	}
	mustCreate(t, http.MethodPost, srv.URL+"/blueprint/gaps", map[string]any{
		"node": "use/invoice", "lane": "backstage", "kind": "流程", "question": "退款流程没画？",
	}, http.StatusCreated)
	mustCreate(t, http.MethodPost, srv.URL+"/blueprint/gaps", map[string]any{
		"node": "use/invoice", "lane": "support", "kind": "人", "question": "谁值班？",
	}, http.StatusCreated)

	for _, bad := range []map[string]any{
		{"node": "use/invoice", "lane": "support", "kind": "其他", "question": "x"},
		{"node": "use/invoice", "lane": "customer", "kind": "知识", "question": "x"},
		{"node": "use/invoice", "lane": "support", "kind": "知识", "question": ""},
		{"node": "bad", "lane": "support", "kind": "知识", "question": "x"},
	} {
		status, _, raw := do(t, http.MethodPost, srv.URL+"/blueprint/gaps", "Bearer ok", bad)
		assertError(t, status, raw, http.StatusBadRequest, "invalid_argument")
	}

	missing := mustDecode[MissingView](t, mustStatus200(t, srv.URL+"/blueprint/missing", "", nil))
	if got := gapIDs(missing.Gaps); len(got) != 3 {
		t.Fatalf("missing gaps = %v, want 3 条", got)
	}
	missing = mustDecode[MissingView](t, mustStatus200(t, srv.URL+"/blueprint/missing?lane=knowledge", "", nil))
	if got := gapIDs(missing.Gaps); len(got) != 1 || got[0] != "gap-1" {
		t.Fatalf("knowledge gaps = %v, want [gap-1]", got)
	}
	missing = mustDecode[MissingView](t, mustStatus200(t, srv.URL+"/blueprint/missing?lane=process", "", nil))
	if got := gapIDs(missing.Gaps); len(got) != 1 || got[0] != "gap-2" {
		t.Fatalf("process gaps = %v, want [gap-2]", got)
	}
	status, _, raw := do(t, http.MethodGet, srv.URL+"/blueprint/missing?lane=bogus", "", nil)
	assertError(t, status, raw, http.StatusBadRequest, "invalid_argument")

	// 节点视图带 open 缺口。
	nodeView := mustDecode[NodeView](t, mustStatus200(t, srv.URL+"/blueprint/nodes/use/invoice", "", nil))
	if len(nodeView.Gaps) != 3 || nodeView.Gaps[0].ID != "gap-1" {
		t.Fatalf("节点缺口 = %+v, want 3 条", nodeView.Gaps)
	}

	// resolve：missing 不再列入，节点视图也不再挂。
	raw = mustCreate(t, http.MethodPost, srv.URL+"/blueprint/gaps/gap-1/resolve", nil, http.StatusOK)
	if g := mustDecode[Gap](t, raw); g.Status != "resolved" {
		t.Fatalf("resolve 后 status = %q", g.Status)
	}
	missing = mustDecode[MissingView](t, mustStatus200(t, srv.URL+"/blueprint/missing", "", nil))
	if got := gapIDs(missing.Gaps); len(got) != 2 || containsString(got, "gap-1") {
		t.Fatalf("resolve 后 missing = %v, want 不含 gap-1", got)
	}
	missing = mustDecode[MissingView](t, mustStatus200(t, srv.URL+"/blueprint/missing?lane=knowledge", "", nil))
	if len(missing.Gaps) != 0 {
		t.Fatalf("resolve 后 knowledge gaps = %v, want 空", gapIDs(missing.Gaps))
	}
	nodeView = mustDecode[NodeView](t, mustStatus200(t, srv.URL+"/blueprint/nodes/use/invoice", "", nil))
	if len(nodeView.Gaps) != 2 {
		t.Fatalf("resolve 后节点缺口 = %v, want 2 条 open", gapIDsGapBrief(nodeView.Gaps))
	}

	// reopen：回到 missing 与节点视图。
	raw = mustCreate(t, http.MethodPost, srv.URL+"/blueprint/gaps/gap-1/reopen", nil, http.StatusOK)
	if g := mustDecode[Gap](t, raw); g.Status != "open" {
		t.Fatalf("reopen 后 status = %q", g.Status)
	}
	missing = mustDecode[MissingView](t, mustStatus200(t, srv.URL+"/blueprint/missing", "", nil))
	if got := gapIDs(missing.Gaps); len(got) != 3 || !containsString(got, "gap-1") {
		t.Fatalf("reopen 后 missing = %v, want 含 gap-1", got)
	}

	status, _, raw = do(t, http.MethodPost, srv.URL+"/blueprint/gaps/gap-99/resolve", "Bearer ok", nil)
	assertError(t, status, raw, http.StatusNotFound, "not_found")
	status, _, raw = do(t, http.MethodPost, srv.URL+"/blueprint/gaps/gap-99/reopen", "Bearer ok", nil)
	assertError(t, status, raw, http.StatusNotFound, "not_found")
}

func gapIDsGapBrief(gaps []GapBrief) []string {
	out := make([]string, 0, len(gaps))
	for _, g := range gaps {
		out = append(out, g.ID)
	}
	return out
}

// 维护接口一律要 Bearer：无令牌 401 authorization_required，失效令牌 401 token_revoked。
func TestMaintenanceRequiresAuth(t *testing.T) {
	srv, _ := newTestEnv(t)

	endpoints := []struct {
		method string
		path   string
		body   any
	}{
		{http.MethodPost, "/blueprint/stages", map[string]any{"stage": "use", "title": "使用", "order": 1}},
		{http.MethodPut, "/blueprint/stages/use", map[string]any{"title": "x"}},
		{http.MethodPost, "/blueprint/stages/use/move", map[string]any{"order": 1}},
		{http.MethodPost, "/blueprint/nodes", map[string]any{"node": "use/voucher", "stage": "use", "lane": "backstage"}},
		{http.MethodPut, "/blueprint/nodes/use/voucher", map[string]any{"lane": "frontstage"}},
		{http.MethodDelete, "/blueprint/nodes/use/voucher", nil},
		{http.MethodPost, "/blueprint/relations", map[string]any{"type": "sequence", "from": "use", "to": "use/voucher"}},
		{http.MethodDelete, "/blueprint/relations/rel-1", nil},
		{http.MethodPost, "/blueprint/nodes/use/voucher/link", map[string]any{"slug": "voucher-how-to-use"}},
		{http.MethodDelete, "/blueprint/nodes/use/voucher/link/voucher-how-to-use", nil},
		{http.MethodPost, "/blueprint/gaps", map[string]any{"node": "use/voucher", "lane": "support", "kind": "知识", "question": "x"}},
		{http.MethodPost, "/blueprint/gaps/gap-1/resolve", nil},
		{http.MethodPost, "/blueprint/gaps/gap-1/reopen", nil},
	}
	for _, ep := range endpoints {
		t.Run(ep.method+" "+ep.path, func(t *testing.T) {
			status, hdr, raw := do(t, ep.method, srv.URL+ep.path, "", ep.body)
			assertError(t, status, raw, http.StatusUnauthorized, identity.CodeAuthorizationRequired)
			if got := hdr.Get("WWW-Authenticate"); got != identity.ChallengeNoCredentials {
				t.Fatalf("WWW-Authenticate = %q, want %q", got, identity.ChallengeNoCredentials)
			}

			status, hdr, raw = do(t, ep.method, srv.URL+ep.path, "Bearer revoked", ep.body)
			assertError(t, status, raw, http.StatusUnauthorized, identity.CodeTokenRevoked)
			if got := hdr.Get("WWW-Authenticate"); !strings.Contains(got, `error="invalid_token"`) {
				t.Fatalf("revoked WWW-Authenticate = %q", got)
			}
		})
	}
}
