package tickets

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"

	"github.com/quanttide/qtcloud-support-provider/internal/store"
)

var testNow = time.Date(2026, 9, 1, 2, 10, 0, 0, time.UTC)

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

type testEnv struct {
	t   *testing.T
	srv *httptest.Server
	svc *Service
	st  store.Store
}

func newEnvWithStore(t *testing.T, st store.Store) *testEnv {
	t.Helper()
	up := startMockAuth(t)
	auth := identity.New(up.URL + "/qtcloud-auth")
	auth.HTTPClient = &http.Client{Timeout: 5 * time.Second}

	svc := New(st, auth)
	svc.Now = func() time.Time { return testNow }

	mux := http.NewServeMux()
	svc.Routes(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	return &testEnv{t: t, srv: srv, svc: svc, st: st}
}

func newEnv(t *testing.T) *testEnv {
	t.Helper()
	st, err := store.New(store.Config{Driver: "file", Path: t.TempDir(), Key: "support.json"})
	if err != nil {
		t.Fatalf("建 file store: %v", err)
	}
	return newEnvWithStore(t, st)
}

func (e *testEnv) do(method, path, auth, body string) (*http.Response, []byte) {
	e.t.Helper()
	var rdr io.Reader
	if body != "" {
		rdr = bytes.NewBufferString(body)
	}
	req, err := http.NewRequest(method, e.srv.URL+path, rdr)
	if err != nil {
		e.t.Fatalf("构造请求: %v", err)
	}
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatalf("发请求: %v", err)
	}
	raw, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		e.t.Fatalf("读响应体: %v", err)
	}
	return resp, raw
}

type ticketView struct {
	No          string  `json:"no"`
	Title       string  `json:"title"`
	Customer    string  `json:"customer"`
	Status      string  `json:"status"`
	Outcome     *string `json:"outcome"`
	SubmittedBy *string `json:"submitted_by"`
	Actor       string  `json:"actor"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
	Done        bool    `json:"done"`
}

type logView struct {
	Seq       int    `json:"seq"`
	Asked     string `json:"asked"`
	Answered  string `json:"answered"`
	Basis     string `json:"basis"`
	Outcome   string `json:"outcome"`
	Confirmed bool   `json:"confirmed"`
	At        string `json:"at"`
	Actor     string `json:"actor"`
	Corrects  *int   `json:"corrects"`
}

type detailView struct {
	ticketView
	Logs []logView `json:"logs"`
}

type errorView struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func (e *testEnv) submit(title, customer string) ticketView {
	e.t.Helper()
	body, _ := json.Marshal(map[string]any{"title": title, "customer": customer})
	resp, raw := e.do(http.MethodPost, "/tickets", "Bearer ok", string(body))
	if resp.StatusCode != http.StatusCreated {
		e.t.Fatalf("提交工单 status = %d, want 201（%s）", resp.StatusCode, raw)
	}
	var tv ticketView
	if err := json.Unmarshal(raw, &tv); err != nil {
		e.t.Fatalf("解析工单响应: %v（%s）", err, raw)
	}
	return tv
}

func (e *testEnv) appendLog(no, body, auth string) (*http.Response, []byte) {
	e.t.Helper()
	return e.do(http.MethodPost, "/tickets/"+url.PathEscape(no)+"/logs", auth, body)
}

func (e *testEnv) getDetail(no, auth string) (*http.Response, detailView) {
	e.t.Helper()
	resp, raw := e.do(http.MethodGet, "/tickets/"+url.PathEscape(no), auth, "")
	var dv detailView
	if resp.StatusCode == http.StatusOK {
		if err := json.Unmarshal(raw, &dv); err != nil {
			e.t.Fatalf("解析详情响应: %v（%s）", err, raw)
		}
	}
	return resp, dv
}

func decodeError(t *testing.T, raw []byte) string {
	t.Helper()
	var ev errorView
	if err := json.Unmarshal(raw, &ev); err != nil {
		t.Fatalf("错误响应不是 JSON：%v（%s）", err, raw)
	}
	if ev.Error.Code == "" || ev.Error.Message == "" {
		t.Fatalf("错误响应缺 code/message：%s", raw)
	}
	return ev.Error.Code
}

// 提交成功发号且读得回；落盘对象键符合布局。
func TestSubmitAndRead(t *testing.T) {
	e := newEnv(t)

	resp, raw := e.do(http.MethodPost, "/tickets", "Bearer ok",
		`{"title":"代金券怎么用、怎么挣","customer":"客户 H","submitted_by":"内部-01"}`)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want 201（%s）", resp.StatusCode, raw)
	}
	var tv ticketView
	if err := json.Unmarshal(raw, &tv); err != nil {
		t.Fatalf("解析: %v", err)
	}
	if tv.No != "2026-09-01#1" {
		t.Fatalf("no = %q, want 2026-09-01#1", tv.No)
	}
	if tv.Status != StatusPending {
		t.Fatalf("status = %q, want %q", tv.Status, StatusPending)
	}
	if tv.Outcome != nil {
		t.Fatalf("outcome = %v, want nil", *tv.Outcome)
	}
	if tv.SubmittedBy == nil || *tv.SubmittedBy != "内部-01" {
		t.Fatalf("submitted_by = %v, want 内部-01", tv.SubmittedBy)
	}
	if tv.Actor != "内部-01" {
		t.Fatalf("actor = %q, want 内部-01", tv.Actor)
	}
	if tv.CreatedAt != "2026-09-01T02:10:00Z" || tv.UpdatedAt != tv.CreatedAt {
		t.Fatalf("时间 = %q/%q", tv.CreatedAt, tv.UpdatedAt)
	}
	if tv.Done {
		t.Fatalf("新工单 done 应为 false")
	}

	// 对象键：tickets/<年-月>/<no>.json
	if _, found, err := e.st.Get("tickets/2026-09/2026-09-01#1.json"); err != nil || !found {
		t.Fatalf("对象键未落盘：found=%v err=%v", found, err)
	}

	// GET 单张
	dresp, dv := e.getDetail(tv.No, "Bearer ok")
	if dresp.StatusCode != http.StatusOK {
		t.Fatalf("GET 详情 status = %d, want 200", dresp.StatusCode)
	}
	if dv.No != tv.No || dv.Title != tv.Title || dv.Customer != "客户 H" || dv.Done {
		t.Fatalf("详情不符：%+v", dv)
	}
	if dv.Logs == nil || len(dv.Logs) != 0 {
		t.Fatalf("logs = %v, want []", dv.Logs)
	}

	// GET 清单
	lresp, lraw := e.do(http.MethodGet, "/tickets", "Bearer ok", "")
	if lresp.StatusCode != http.StatusOK {
		t.Fatalf("GET 清单 status = %d, want 200", lresp.StatusCode)
	}
	var list []ticketView
	if err := json.Unmarshal(lraw, &list); err != nil {
		t.Fatalf("解析清单: %v（%s）", err, lraw)
	}
	if len(list) != 1 || list[0].No != tv.No || list[0].Done {
		t.Fatalf("清单不符：%+v", list)
	}
}

// 同日第二张号递增。
func TestSecondTicketIncrements(t *testing.T) {
	e := newEnv(t)
	first := e.submit("第一张", "客户 A")
	second := e.submit("第二张", "客户 B")
	if first.No != "2026-09-01#1" {
		t.Fatalf("first no = %q", first.No)
	}
	if second.No != "2026-09-01#2" {
		t.Fatalf("second no = %q, want 2026-09-01#2", second.No)
	}
	if _, found, err := e.st.Get("tickets/2026-09/2026-09-01#2.json"); err != nil || !found {
		t.Fatalf("第二张未落盘：found=%v err=%v", found, err)
	}
}

// hideListStore 模拟拿号时看不见已有序号（并发竞态）：List 返回空，Get 照实。
type hideListStore struct{ store.Store }

func (hideListStore) List(string) ([]store.Object, error) { return nil, nil }

// 同 no 重提 → 409 conflict。
func TestDuplicateNoConflict(t *testing.T) {
	base, err := store.New(store.Config{Driver: "file", Path: t.TempDir(), Key: "support.json"})
	if err != nil {
		t.Fatal(err)
	}
	seed := `{"no":"2026-09-01#1","title":"已存在","customer":"客户 X","status":"待应答","outcome":null,"submitted_by":null,"created_at":"2026-09-01T02:10:00Z","updated_at":"2026-09-01T02:10:00Z"}`
	if err := base.Put("tickets/2026-09/2026-09-01#1.json", []byte(seed)); err != nil {
		t.Fatal(err)
	}
	e := newEnvWithStore(t, hideListStore{base})

	resp, raw := e.do(http.MethodPost, "/tickets", "Bearer ok",
		`{"title":"重提","customer":"客户 H"}`)
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("status = %d, want 409（%s）", resp.StatusCode, raw)
	}
	if code := decodeError(t, raw); code != "conflict" {
		t.Fatalf("code = %q, want conflict", code)
	}
}

// GET 系列无令牌 401，带令牌 200。
func TestReadRequiresAuth(t *testing.T) {
	e := newEnv(t)
	tv := e.submit("读面鉴权", "客户 A")

	cases := []struct {
		name   string
		path   string
		auth   string
		status int
	}{
		{"list_no_token", "/tickets", "", http.StatusUnauthorized},
		{"detail_no_token", "/tickets/" + url.PathEscape(tv.No), "", http.StatusUnauthorized},
		{"list_revoked", "/tickets", "Bearer revoked", http.StatusUnauthorized},
		{"list_ok", "/tickets", "Bearer ok", http.StatusOK},
		{"detail_ok", "/tickets/" + url.PathEscape(tv.No), "Bearer ok", http.StatusOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resp, raw := e.do(http.MethodGet, tc.path, tc.auth, "")
			if resp.StatusCode != tc.status {
				t.Fatalf("status = %d, want %d（%s）", resp.StatusCode, tc.status, raw)
			}
			if tc.status == http.StatusUnauthorized {
				if code := decodeError(t, raw); code == "" {
					t.Fatalf("缺错误码")
				}
			}
		})
	}
}

// 写面也需要 Bearer。
func TestWritesRequireAuth(t *testing.T) {
	e := newEnv(t)
	dresp, raw := e.do(http.MethodPost, "/tickets", "", `{"title":"x","customer":"客户 A"}`)
	if dresp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("无令牌提交 status = %d, want 401（%s）", dresp.StatusCode, raw)
	}
	tv := e.submit("日志鉴权", "客户 A")
	resp, raw := e.appendLog(tv.No, `{"asked":"q","answered":"a","basis":"b"}`, "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("无令牌追加日志 status = %d, want 401（%s）", resp.StatusCode, raw)
	}
	rresp, _ := e.do(http.MethodPost, "/tickets/"+url.PathEscape(tv.No)+"/confirm", "", "")
	if rresp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("无令牌 confirm status = %d, want 401", rresp.StatusCode)
	}
}

// 日志追加 seq 递增、按 seq 升序读回、只增不改（PUT/DELETE 不匹配任何路由）。
func TestLogAppendSeqAndImmutable(t *testing.T) {
	e := newEnv(t)
	tv := e.submit("日志测试", "客户 H")

	resp, raw := e.appendLog(tv.No, `{"asked":"问了什么","answered":"答了什么","basis":"依据"}`, "Bearer ok")
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("追加日志 status = %d, want 201（%s）", resp.StatusCode, raw)
	}
	var l1 logView
	if err := json.Unmarshal(raw, &l1); err != nil {
		t.Fatalf("解析日志: %v", err)
	}
	if l1.Seq != 1 || l1.Confirmed || l1.At != "2026-09-01T02:10:00Z" || l1.Actor != "zhangsan" {
		t.Fatalf("日志 1 不符：%+v", l1)
	}
	if l1.Outcome != "" || l1.Corrects != nil {
		t.Fatalf("未传 outcome/corrects 应省略：%+v", l1)
	}
	if _, found, err := e.st.Get("tickets/2026-09/" + tv.No + "/logs/01.json"); err != nil || !found {
		t.Fatalf("日志对象键未落盘：found=%v err=%v", found, err)
	}

	resp, raw = e.appendLog(tv.No,
		`{"asked":"追问","answered":"再答","basis":"依据二","outcome":"已确认","corrects":1}`, "Bearer ok")
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("追加第二条日志 status = %d, want 201（%s）", resp.StatusCode, raw)
	}
	var l2 logView
	if err := json.Unmarshal(raw, &l2); err != nil {
		t.Fatalf("解析日志 2: %v", err)
	}
	if l2.Seq != 2 || l2.Outcome != "已确认" || l2.Confirmed || l2.Corrects == nil || *l2.Corrects != 1 {
		t.Fatalf("日志 2 不符：%+v", l2)
	}
	if _, found, err := e.st.Get("tickets/2026-09/" + tv.No + "/logs/02.json"); err != nil || !found {
		t.Fatalf("第二条日志对象键未落盘：found=%v err=%v", found, err)
	}

	// 读回：日志按 seq 升序，工单状态转已应答。
	dresp, dv := e.getDetail(tv.No, "Bearer ok")
	if dresp.StatusCode != http.StatusOK {
		t.Fatalf("GET 详情 status = %d", dresp.StatusCode)
	}
	if len(dv.Logs) != 2 || dv.Logs[0].Seq != 1 || dv.Logs[1].Seq != 2 {
		t.Fatalf("日志序不符：%+v", dv.Logs)
	}
	if dv.Status != StatusAnswered {
		t.Fatalf("status = %q, want %q", dv.Status, StatusAnswered)
	}

	// PUT / DELETE 到 /logs：不匹配任何路由（405/404），非 2xx。
	for _, method := range []string{http.MethodPut, http.MethodDelete} {
		rresp, rraw := e.do(method, "/tickets/"+url.PathEscape(tv.No)+"/logs", "Bearer ok",
			`{"asked":"改","answered":"改","basis":"改"}`)
		if rresp.StatusCode >= 200 && rresp.StatusCode < 300 {
			t.Fatalf("%s /logs 竟然 2xx：%d（%s）", method, rresp.StatusCode, rraw)
		}
		if rresp.StatusCode != http.StatusMethodNotAllowed && rresp.StatusCode != http.StatusNotFound {
			t.Fatalf("%s /logs status = %d, want 404/405", method, rresp.StatusCode)
		}
	}
	// 单条日志路径同样不可改。
	for _, method := range []string{http.MethodPut, http.MethodDelete} {
		rresp, _ := e.do(method, "/tickets/"+url.PathEscape(tv.No)+"/logs/01.json", "Bearer ok", "")
		if rresp.StatusCode >= 200 && rresp.StatusCode < 300 {
			t.Fatalf("%s /logs/01.json 竟然 2xx：%d", method, rresp.StatusCode)
		}
	}
}

// 四格枚举越界 400；收格后 status=已结束；重复 close 以最后一次为准。
func TestCloseOutcomeValidation(t *testing.T) {
	e := newEnv(t)
	tv := e.submit("收格测试", "客户 H")

	// 日志里的 outcome 越界
	rresp, raw := e.appendLog(tv.No,
		`{"asked":"q","answered":"a","basis":"b","outcome":"失败"}`, "Bearer ok")
	if rresp.StatusCode != http.StatusBadRequest {
		t.Fatalf("日志 outcome 越界 status = %d, want 400（%s）", rresp.StatusCode, raw)
	}
	if code := decodeError(t, raw); code != "invalid_argument" {
		t.Fatalf("code = %q, want invalid_argument", code)
	}

	// close 的 outcome 越界
	cresp, raw := e.do(http.MethodPost, "/tickets/"+url.PathEscape(tv.No)+"/close", "Bearer ok", `{"outcome":"失败"}`)
	if cresp.StatusCode != http.StatusBadRequest {
		t.Fatalf("close outcome 越界 status = %d, want 400（%s）", cresp.StatusCode, raw)
	}
	if code := decodeError(t, raw); code != "invalid_argument" {
		t.Fatalf("code = %q, want invalid_argument", code)
	}

	// 四格都合法（逐格校验不越界）
	for _, outcome := range []string{OutcomeConfirmed, OutcomeTimeout, OutcomeNoReply, OutcomeTransferred} {
		resp, raw := e.do(http.MethodPost, "/tickets/"+url.PathEscape(tv.No)+"/close", "Bearer ok",
			`{"outcome":"`+outcome+`"}`)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("close %s status = %d, want 200（%s）", outcome, resp.StatusCode, raw)
		}
		var dv detailView
		if err := json.Unmarshal(raw, &dv); err != nil {
			t.Fatalf("解析 close 响应: %v", err)
		}
		if dv.Status != StatusClosed {
			t.Fatalf("status = %q, want %q", dv.Status, StatusClosed)
		}
		if dv.Outcome == nil || *dv.Outcome != outcome {
			t.Fatalf("outcome = %v, want %q", dv.Outcome, outcome)
		}
	}

	// 最后一次为准
	resp, raw := e.do(http.MethodPost, "/tickets/"+url.PathEscape(tv.No)+"/close", "Bearer ok", `{"outcome":"转出"}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("再次 close status = %d", resp.StatusCode)
	}
	_, dv := e.getDetail(tv.No, "Bearer ok")
	if dv.Outcome == nil || *dv.Outcome != OutcomeTransferred {
		t.Fatalf("outcome = %v, want 转出", dv.Outcome)
	}
}

// confirm 把最新一条日志置 confirmed=true 且 done=true；decline 定客户不回且不算办完。
func TestConfirmMakesDone(t *testing.T) {
	e := newEnv(t)
	tv := e.submit("确认测试", "客户 H")
	resp, raw := e.appendLog(tv.No, `{"asked":"q1","answered":"a1","basis":"b1"}`, "Bearer ok")
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("追加日志 status = %d（%s）", resp.StatusCode, raw)
	}
	resp, _ = e.appendLog(tv.No, `{"asked":"q2","answered":"a2","basis":"b2"}`, "Bearer ok")
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("追加第二条日志 status = %d", resp.StatusCode)
	}

	_, dv := e.getDetail(tv.No, "Bearer ok")
	if dv.Done {
		t.Fatalf("确认前 done 应为 false")
	}
	if dv.Logs[1].Confirmed {
		t.Fatalf("确认前最新日志 confirmed 应为 false")
	}

	cresp, craw := e.do(http.MethodPost, "/tickets/"+url.PathEscape(tv.No)+"/confirm", "Bearer ok", "")
	if cresp.StatusCode != http.StatusOK {
		t.Fatalf("confirm status = %d, want 200（%s）", cresp.StatusCode, craw)
	}
	var cdv detailView
	if err := json.Unmarshal(craw, &cdv); err != nil {
		t.Fatalf("解析 confirm 响应: %v", err)
	}
	if !cdv.Done {
		t.Fatalf("confirm 响应 done 应为 true")
	}
	if cdv.Outcome == nil || *cdv.Outcome != OutcomeConfirmed {
		t.Fatalf("outcome = %v, want 已确认", cdv.Outcome)
	}
	if len(cdv.Logs) != 2 || !cdv.Logs[1].Confirmed || cdv.Logs[0].Confirmed {
		t.Fatalf("应只确认最新一条日志：%+v", cdv.Logs)
	}
	// 不再把已确认日志改回
	_, dv = e.getDetail(tv.No, "Bearer ok")
	if !dv.Done || !dv.Logs[1].Confirmed || dv.Logs[0].Confirmed {
		t.Fatalf("读回确认状态不符：done=%v logs=%+v", dv.Done, dv.Logs)
	}
	// 清单里也吐 done=true
	_, lraw := e.do(http.MethodGet, "/tickets", "Bearer ok", "")
	var list []ticketView
	if err := json.Unmarshal(lraw, &list); err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || !list[0].Done {
		t.Fatalf("清单 done 应为 true：%+v", list)
	}

	// decline：新工单 outcome=客户不回，done 仍 false
	tv2 := e.submit("拒绝测试", "客户 B")
	e.appendLog(tv2.No, `{"asked":"q","answered":"a","basis":"b"}`, "Bearer ok")
	dresp, draw := e.do(http.MethodPost, "/tickets/"+url.PathEscape(tv2.No)+"/decline", "Bearer ok", "")
	if dresp.StatusCode != http.StatusOK {
		t.Fatalf("decline status = %d, want 200（%s）", dresp.StatusCode, draw)
	}
	var ddv detailView
	if err := json.Unmarshal(draw, &ddv); err != nil {
		t.Fatal(err)
	}
	if ddv.Outcome == nil || *ddv.Outcome != OutcomeNoReply {
		t.Fatalf("decline outcome = %v, want 客户不回", ddv.Outcome)
	}
	if ddv.Done || ddv.Logs[0].Confirmed {
		t.Fatalf("decline 后不应 done=true")
	}
}

// 没有日志不能 confirm。
func TestConfirmWithoutLogs(t *testing.T) {
	e := newEnv(t)
	tv := e.submit("无日志确认", "客户 H")
	resp, raw := e.do(http.MethodPost, "/tickets/"+url.PathEscape(tv.No)+"/confirm", "Bearer ok", "")
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400（%s）", resp.StatusCode, raw)
	}
}

// 非法 no / 缺字段 / 未知字段 → 400；不存在的工单 → 404。
func TestValidationAndNotFound(t *testing.T) {
	e := newEnv(t)

	invalidNos := []string{"bad-no", "2026-13-01#1", "2026-09-01#0", "2026-09-01"}
	for _, no := range invalidNos {
		for _, tc := range []struct {
			method string
			path   string
			body   string
		}{
			{http.MethodGet, "/tickets/" + url.PathEscape(no), ""},
			{http.MethodPost, "/tickets/" + url.PathEscape(no) + "/logs", `{"asked":"q","answered":"a","basis":"b"}`},
			{http.MethodPost, "/tickets/" + url.PathEscape(no) + "/close", `{"outcome":"超时"}`},
			{http.MethodPost, "/tickets/" + url.PathEscape(no) + "/confirm", ""},
			{http.MethodPost, "/tickets/" + url.PathEscape(no) + "/decline", ""},
		} {
			resp, raw := e.do(tc.method, tc.path, "Bearer ok", tc.body)
			if resp.StatusCode != http.StatusBadRequest {
				t.Fatalf("%s %s（非法 no %q）status = %d, want 400（%s）",
					tc.method, tc.path, no, resp.StatusCode, raw)
			}
			if code := decodeError(t, raw); code != "invalid_argument" {
				t.Fatalf("非法 no code = %q, want invalid_argument", code)
			}
		}
	}

	// 合规但不存在
	resp, raw := e.do(http.MethodGet, "/tickets/"+url.PathEscape("2026-09-01#9"), "Bearer ok", "")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("不存在工单 status = %d, want 404（%s）", resp.StatusCode, raw)
	}
	if code := decodeError(t, raw); code != "not_found" {
		t.Fatalf("code = %q, want not_found", code)
	}

	// 提交缺字段 / 未知字段
	for _, body := range []string{
		`{"title":"","customer":"客户 A"}`,
		`{"customer":"客户 A"}`,
		`{"title":"标题"}`,
		`{"title":"标题","customer":""}`,
		`{"title":"标题","customer":"客户 A","no":"2026-09-01#1"}`,
		`not json`,
		``,
	} {
		resp, raw := e.do(http.MethodPost, "/tickets", "Bearer ok", body)
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("提交 %q status = %d, want 400（%s）", body, resp.StatusCode, raw)
		}
	}

	tv := e.submit("字段校验", "客户 A")
	for _, body := range []string{
		`{"asked":"","answered":"a","basis":"b"}`,
		`{"answered":"a","basis":"b"}`,
		`{"asked":"q","basis":"b"}`,
		`{"asked":"q","answered":"a"}`,
		`{"asked":"q","answered":"a","basis":"b","outcome":"越界"}`,
		`{"asked":"q","answered":"a","basis":"b","corrects":9}`,
		`{"asked":"q","answered":"a","basis":"b","corrects":0}`,
	} {
		resp, raw := e.appendLog(tv.No, body, "Bearer ok")
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("日志 %q status = %d, want 400（%s）", body, resp.StatusCode, raw)
		}
	}
	resp, raw = e.do(http.MethodPost, "/tickets/"+url.PathEscape(tv.No)+"/close", "Bearer ok", `{}`)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("close 缺 outcome status = %d, want 400（%s）", resp.StatusCode, raw)
	}
}

// 过滤参数 status / outcome / limit。
func TestListFilters(t *testing.T) {
	e := newEnv(t)
	a := e.submit("甲", "客户 A")
	_ = a
	b := e.submit("乙", "客户 B")
	_ = b

	resp, raw := e.do(http.MethodPost, "/tickets/"+url.PathEscape(a.No)+"/close", "Bearer ok", `{"outcome":"超时"}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("close status = %d（%s）", resp.StatusCode, raw)
	}

	getList := func(query string) []ticketView {
		t.Helper()
		resp, raw := e.do(http.MethodGet, "/tickets?"+query, "Bearer ok", "")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET /tickets?%s status = %d（%s）", query, resp.StatusCode, raw)
		}
		var list []ticketView
		if err := json.Unmarshal(raw, &list); err != nil {
			t.Fatalf("解析清单: %v", err)
		}
		return list
	}

	if got := getList("status=" + url.QueryEscape(StatusClosed)); len(got) != 1 || got[0].No != a.No {
		t.Fatalf("status 过滤不符：%+v", got)
	}
	if got := getList("status=" + url.QueryEscape(StatusPending)); len(got) != 1 || got[0].No != b.No {
		t.Fatalf("status=待应答 过滤不符：%+v", got)
	}
	if got := getList("outcome=" + url.QueryEscape(OutcomeTimeout)); len(got) != 1 || got[0].No != a.No {
		t.Fatalf("outcome 过滤不符：%+v", got)
	}
	if got := getList("outcome=" + url.QueryEscape(OutcomeTransferred)); len(got) != 0 {
		t.Fatalf("outcome=转出 应空：%+v", got)
	}
	if got := getList("limit=1"); len(got) != 1 {
		t.Fatalf("limit=1 应 1 条，got %d", len(got))
	}
	if got := getList("status=" + url.QueryEscape("不存在")); len(got) != 0 {
		t.Fatalf("未知 status 应空：%+v", got)
	}

	for _, q := range []string{"limit=abc", "limit=0", "limit=-1"} {
		resp, raw := e.do(http.MethodGet, "/tickets?"+q, "Bearer ok", "")
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("%s status = %d, want 400（%s）", q, resp.StatusCode, raw)
		}
	}
}

// 日志只增不改的守卫：路由表里没有 PUT/DELETE 到 /logs。
func TestNoLogMutationRoutes(t *testing.T) {
	e := newEnv(t)
	tv := e.submit("守卫", "客户 A")
	for _, method := range []string{http.MethodPut, http.MethodPatch, http.MethodDelete} {
		resp, raw := e.do(method, "/tickets/"+url.PathEscape(tv.No)+"/logs/01.json", "Bearer ok", "")
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			t.Fatalf("%s 日志路径竟然 2xx：%d（%s）", method, resp.StatusCode, raw)
		}
		if strings.TrimSpace(string(raw)) == "" && resp.StatusCode == http.StatusOK {
			t.Fatalf("空响应 200 不合法")
		}
	}
}
