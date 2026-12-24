// Package tickets 是工单与工作日志的数据面：提交、读、日志追加、四格结局收格
// 与客户确认/拒绝。
//
// 对象键布局：
//   - 工单：tickets/<年-月>/<no>.json
//   - 日志：tickets/<年-月>/<no>/logs/<两位数序>.json（只增不改）
//
// 读面（GET /tickets*）与写面一样都要 Bearer：工单与日志不公开。
// 身份判定交 identity 客户端，失败一律 identity.WriteHTTPError。
package tickets

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"

	"github.com/quanttide/qtcloud-support-provider/internal/store"
)

// 工单状态。
const (
	StatusPending  = "待应答"
	StatusAnswered = "已应答"
	StatusClosed   = "已结束"
)

// 四格结局：四格平权，不设权重，接口层不出现「失败」语义。
const (
	OutcomeConfirmed   = "已确认"
	OutcomeTimeout     = "超时"
	OutcomeNoReply     = "客户不回"
	OutcomeTransferred = "转出"
)

var validOutcomes = map[string]bool{
	OutcomeConfirmed:   true,
	OutcomeTimeout:     true,
	OutcomeNoReply:     true,
	OutcomeTransferred: true,
}

// noPattern 是工单号形状：<年-月-日>#<当日序>，如 2026-09-01#1。
var noPattern = regexp.MustCompile(`^(\d{4})-(\d{2})-(\d{2})#([1-9][0-9]*)$`)

var errDuplicateNo = errors.New("工单号已存在")

// Service 是工单资源包；api 包只负责装配（(*Service).Routes）。
type Service struct {
	Store store.Store
	Auth  *identity.Client
	Now   func() time.Time
}

// New 建工单服务，Now 缺省 time.Now。
func New(st store.Store, auth *identity.Client) *Service {
	return &Service{Store: st, Auth: auth, Now: time.Now}
}

// Routes 注册全部工单路由（路径直挂，不带 /api/v1）。
// 日志只增不改：绝不注册 PUT/DELETE 到 /logs 的路径。
func (s *Service) Routes(mux *http.ServeMux) {
	mux.HandleFunc("POST /tickets", s.handleSubmit)
	mux.HandleFunc("GET /tickets", s.handleList)
	mux.HandleFunc("GET /tickets/{no}", s.handleGet)
	mux.HandleFunc("POST /tickets/{no}/logs", s.handleAppendLog)
	mux.HandleFunc("POST /tickets/{no}/close", s.handleClose)
	mux.HandleFunc("POST /tickets/{no}/confirm", s.handleConfirm)
	mux.HandleFunc("POST /tickets/{no}/decline", s.handleDecline)
}

// ticketRecord 是落盘形状；done 由读时按日志聚合，不落库。
type ticketRecord struct {
	No          string  `json:"no"`
	Title       string  `json:"title"`
	Customer    string  `json:"customer"`
	Status      string  `json:"status"`
	Outcome     *string `json:"outcome"`
	SubmittedBy *string `json:"submitted_by"`
	Actor       string  `json:"actor,omitempty"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
}

// Ticket 是读面模型：工单字段 + done（办完 ⇔ 至少一条 confirmed=true 的日志）。
type Ticket struct {
	ticketRecord
	Done bool `json:"done"`
}

// Log 是工作日志（只增不改）。
type Log struct {
	Seq       int    `json:"seq"`
	Asked     string `json:"asked"`
	Answered  string `json:"answered"`
	Basis     string `json:"basis"`
	Outcome   string `json:"outcome,omitempty"`
	Confirmed bool   `json:"confirmed"`
	At        string `json:"at"`
	Actor     string `json:"actor"`
	Corrects  *int   `json:"corrects,omitempty"`
}

// TicketDetail 是单张工单 + 它的日志（按 seq 升序）。
type TicketDetail struct {
	Ticket
	Logs []Log `json:"logs"`
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

func formatTime(t time.Time) string { return t.UTC().Format(time.RFC3339) }

func strPtr(v string) *string { return &v }

// authenticate 回查身份云；失败按 toolkit 码表写 401/502。
func (s *Service) authenticate(w http.ResponseWriter, r *http.Request) (identity.User, bool) {
	if s.Auth == nil {
		internalError(w, "身份客户端未配置")
		return identity.User{}, false
	}
	user, err := s.Auth.UserInfo(r.Context(), r.Header.Get("Authorization"))
	if err != nil {
		identity.WriteHTTPError(w, err)
		return identity.User{}, false
	}
	return user, true
}

func actorOf(user identity.User) string {
	if user.Username != "" {
		return user.Username
	}
	return user.Sub
}

// parseNo 校验并拆解工单号，返回年-月、日期与当日序。
func parseNo(no string) (yearMonth, day string, seq int, ok bool) {
	m := noPattern.FindStringSubmatch(no)
	if m == nil {
		return "", "", 0, false
	}
	day = m[1] + "-" + m[2] + "-" + m[3]
	if _, err := time.Parse("2006-01-02", day); err != nil {
		return "", "", 0, false
	}
	seq, err := strconv.Atoi(m[4])
	if err != nil || seq < 1 {
		return "", "", 0, false
	}
	return day[:7], day, seq, true
}

func pathNo(w http.ResponseWriter, r *http.Request) (string, bool) {
	no := r.PathValue("no")
	if _, _, _, ok := parseNo(no); !ok {
		badRequest(w, "工单号格式不符（应为 <年-月-日>#<当日序>）")
		return "", false
	}
	return no, true
}

// ticketKey 用已校验的 no 拼对象键：tickets/<年-月>/<no>.json。
func ticketKey(no string) string {
	return "tickets/" + no[:7] + "/" + no + ".json"
}

func logsPrefix(no string) string {
	return "tickets/" + no[:7] + "/" + no + "/logs/"
}

func logKey(no string, seq int) string {
	return fmt.Sprintf("%s%02d.json", logsPrefix(no), seq)
}

// nextNo 按当日已有序号发号：取当天最大序号 +1（容忍跳号与已有序号）。
func (s *Service) nextNo(now time.Time) (string, error) {
	day := now.Format("2006-01-02")
	ym := day[:7]
	prefix := "tickets/" + ym + "/"
	objs, err := s.Store.List(prefix)
	if err != nil {
		return "", err
	}
	maxSeq := 0
	for _, obj := range objs {
		rel := strings.TrimPrefix(obj.Key, prefix)
		if rel == obj.Key || strings.Contains(rel, "/") || !strings.HasSuffix(rel, ".json") {
			continue
		}
		base := strings.TrimSuffix(rel, ".json")
		_, d, seq, ok := parseNo(base)
		if !ok || d != day {
			continue
		}
		if seq > maxSeq {
			maxSeq = seq
		}
	}
	no := fmt.Sprintf("%s#%d", day, maxSeq+1)
	_, found, err := s.Store.Get(ticketKey(no))
	if err != nil {
		return "", err
	}
	if found {
		return "", errDuplicateNo
	}
	return no, nil
}

func (s *Service) loadTicket(no string) (ticketRecord, bool, error) {
	data, found, err := s.Store.Get(ticketKey(no))
	if err != nil || !found {
		return ticketRecord{}, found, err
	}
	var rec ticketRecord
	if err := json.Unmarshal(data, &rec); err != nil {
		return ticketRecord{}, false, fmt.Errorf("解析工单 %s 失败：%w", no, err)
	}
	return rec, true, nil
}

func (s *Service) saveTicket(rec ticketRecord) error {
	data, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	return s.Store.Put(ticketKey(rec.No), data)
}

// listLogs 读某工单的全部日志，按 seq 升序；无日志时返回空切片。
func (s *Service) listLogs(no string) ([]Log, error) {
	prefix := logsPrefix(no)
	objs, err := s.Store.List(prefix)
	if err != nil {
		return nil, err
	}
	logs := make([]Log, 0, len(objs))
	for _, obj := range objs {
		rel := strings.TrimPrefix(obj.Key, prefix)
		if rel == obj.Key || strings.Contains(rel, "/") || !strings.HasSuffix(rel, ".json") {
			continue
		}
		data, found, err := s.Store.Get(obj.Key)
		if err != nil {
			return nil, err
		}
		if !found {
			continue
		}
		var lg Log
		if err := json.Unmarshal(data, &lg); err != nil {
			return nil, fmt.Errorf("解析日志 %s 失败：%w", obj.Key, err)
		}
		logs = append(logs, lg)
	}
	sort.Slice(logs, func(i, j int) bool { return logs[i].Seq < logs[j].Seq })
	return logs, nil
}

func (s *Service) saveLog(no string, lg Log) error {
	data, err := json.Marshal(lg)
	if err != nil {
		return err
	}
	return s.Store.Put(logKey(no, lg.Seq), data)
}

func logsDone(logs []Log) bool {
	for _, lg := range logs {
		if lg.Confirmed {
			return true
		}
	}
	return false
}

func (s *Service) writeDetail(w http.ResponseWriter, rec ticketRecord, logs []Log, status int) {
	writeJSON(w, TicketDetail{
		Ticket: Ticket{ticketRecord: rec, Done: logsDone(logs)},
		Logs:   logs,
	}, status)
}

// ---- 处理函数 ----

type submitRequest struct {
	Title       string  `json:"title"`
	Customer    string  `json:"customer"`
	SubmittedBy *string `json:"submitted_by"`
}

// POST /tickets — 提交工单；服务端发号，初始 status=待应答、outcome 空。
func (s *Service) handleSubmit(w http.ResponseWriter, r *http.Request) {
	user, ok := s.authenticate(w, r)
	if !ok {
		return
	}
	var req submitRequest
	if err := decodeJSON(r, &req); err != nil {
		badRequest(w, "请求体不合法："+err.Error())
		return
	}
	if strings.TrimSpace(req.Title) == "" {
		badRequest(w, "缺字段 title")
		return
	}
	if strings.TrimSpace(req.Customer) == "" {
		badRequest(w, "缺字段 customer")
		return
	}
	submittedBy := req.SubmittedBy
	if submittedBy != nil && strings.TrimSpace(*submittedBy) == "" {
		submittedBy = nil
	}
	actor := actorOf(user)
	if submittedBy != nil {
		actor = *submittedBy
	}

	now := s.now()
	no, err := s.nextNo(now)
	if err != nil {
		if errors.Is(err, errDuplicateNo) {
			conflict(w, "工单号已存在")
			return
		}
		internalError(w, "发号失败："+err.Error())
		return
	}
	ts := formatTime(now)
	rec := ticketRecord{
		No:          no,
		Title:       req.Title,
		Customer:    req.Customer,
		Status:      StatusPending,
		Outcome:     nil,
		SubmittedBy: submittedBy,
		Actor:       actor,
		CreatedAt:   ts,
		UpdatedAt:   ts,
	}
	if err := s.saveTicket(rec); err != nil {
		internalError(w, "落盘工单失败："+err.Error())
		return
	}
	writeJSON(w, Ticket{ticketRecord: rec, Done: false}, http.StatusCreated)
}

// GET /tickets — 清单，可 ?status= / ?outcome= / ?limit= 过滤；读面不公开。
func (s *Service) handleList(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.authenticate(w, r); !ok {
		return
	}
	q := r.URL.Query()
	statusFilter := q.Get("status")
	outcomeFilter := q.Get("outcome")
	limit := 0
	if raw := q.Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			badRequest(w, "limit 必须为正整数")
			return
		}
		limit = n
	}

	objs, err := s.Store.List("tickets/")
	if err != nil {
		internalError(w, "列工单失败："+err.Error())
		return
	}
	tickets := make([]Ticket, 0, len(objs))
	for _, obj := range objs {
		rel := strings.TrimPrefix(obj.Key, "tickets/")
		if rel == obj.Key || strings.Count(rel, "/") != 1 || !strings.HasSuffix(rel, ".json") {
			continue
		}
		no := strings.TrimSuffix(rel, ".json")
		if i := strings.LastIndex(no, "/"); i >= 0 {
			no = no[i+1:]
		}
		if _, _, _, ok := parseNo(no); !ok {
			continue
		}
		rec, found, err := s.loadTicket(no)
		if err != nil {
			internalError(w, "读工单失败："+err.Error())
			return
		}
		if !found {
			continue
		}
		if statusFilter != "" && rec.Status != statusFilter {
			continue
		}
		if outcomeFilter != "" && (rec.Outcome == nil || *rec.Outcome != outcomeFilter) {
			continue
		}
		logs, err := s.listLogs(no)
		if err != nil {
			internalError(w, "读日志失败："+err.Error())
			return
		}
		tickets = append(tickets, Ticket{ticketRecord: rec, Done: logsDone(logs)})
		if limit > 0 && len(tickets) >= limit {
			break
		}
	}
	writeJSON(w, tickets, http.StatusOK)
}

// GET /tickets/{no} — 单张工单 + 它的日志（按 seq 升序）。
func (s *Service) handleGet(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.authenticate(w, r); !ok {
		return
	}
	no, ok := pathNo(w, r)
	if !ok {
		return
	}
	rec, found, err := s.loadTicket(no)
	if err != nil {
		internalError(w, "读工单失败："+err.Error())
		return
	}
	if !found {
		notFound(w, "工单不存在")
		return
	}
	logs, err := s.listLogs(no)
	if err != nil {
		internalError(w, "读日志失败："+err.Error())
		return
	}
	s.writeDetail(w, rec, logs, http.StatusOK)
}

type appendLogRequest struct {
	Asked    string  `json:"asked"`
	Answered string  `json:"answered"`
	Basis    string  `json:"basis"`
	Outcome  *string `json:"outcome"`
	Corrects *int    `json:"corrects"`
}

// POST /tickets/{no}/logs — 追加一条工作日志（只增不改）。
func (s *Service) handleAppendLog(w http.ResponseWriter, r *http.Request) {
	user, ok := s.authenticate(w, r)
	if !ok {
		return
	}
	no, ok := pathNo(w, r)
	if !ok {
		return
	}
	var req appendLogRequest
	if err := decodeJSON(r, &req); err != nil {
		badRequest(w, "请求体不合法："+err.Error())
		return
	}
	if strings.TrimSpace(req.Asked) == "" {
		badRequest(w, "缺字段 asked")
		return
	}
	if strings.TrimSpace(req.Answered) == "" {
		badRequest(w, "缺字段 answered")
		return
	}
	if strings.TrimSpace(req.Basis) == "" {
		badRequest(w, "缺字段 basis")
		return
	}
	outcome := ""
	if req.Outcome != nil {
		if !validOutcomes[*req.Outcome] {
			badRequest(w, "outcome 越界（仅允许 已确认 / 超时 / 客户不回 / 转出）")
			return
		}
		outcome = *req.Outcome
	}
	if req.Corrects != nil && *req.Corrects < 1 {
		badRequest(w, "corrects 必须为正整数 seq")
		return
	}

	rec, found, err := s.loadTicket(no)
	if err != nil {
		internalError(w, "读工单失败："+err.Error())
		return
	}
	if !found {
		notFound(w, "工单不存在")
		return
	}
	logs, err := s.listLogs(no)
	if err != nil {
		internalError(w, "读日志失败："+err.Error())
		return
	}
	maxSeq := 0
	for _, lg := range logs {
		if lg.Seq > maxSeq {
			maxSeq = lg.Seq
		}
	}
	if req.Corrects != nil && *req.Corrects > maxSeq {
		badRequest(w, "被更正的日志不存在")
		return
	}

	now := s.now()
	lg := Log{
		Seq:       maxSeq + 1,
		Asked:     req.Asked,
		Answered:  req.Answered,
		Basis:     req.Basis,
		Outcome:   outcome,
		Confirmed: false,
		At:        formatTime(now),
		Actor:     actorOf(user),
		Corrects:  req.Corrects,
	}
	if err := s.saveLog(no, lg); err != nil {
		internalError(w, "落盘日志失败："+err.Error())
		return
	}
	if rec.Status == StatusPending {
		rec.Status = StatusAnswered
	}
	rec.UpdatedAt = lg.At
	if err := s.saveTicket(rec); err != nil {
		internalError(w, "落盘工单失败："+err.Error())
		return
	}
	writeJSON(w, lg, http.StatusCreated)
}

type closeRequest struct {
	Outcome string `json:"outcome"`
}

// POST /tickets/{no}/close — 收格：定 outcome（四格之一），status=已结束。
// 未收格前重复 close 允许，以最后一次为准。
func (s *Service) handleClose(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.authenticate(w, r); !ok {
		return
	}
	no, ok := pathNo(w, r)
	if !ok {
		return
	}
	var req closeRequest
	if err := decodeJSON(r, &req); err != nil {
		badRequest(w, "请求体不合法："+err.Error())
		return
	}
	if !validOutcomes[req.Outcome] {
		badRequest(w, "outcome 越界（仅允许 已确认 / 超时 / 客户不回 / 转出）")
		return
	}
	rec, found, err := s.loadTicket(no)
	if err != nil {
		internalError(w, "读工单失败："+err.Error())
		return
	}
	if !found {
		notFound(w, "工单不存在")
		return
	}
	rec.Status = StatusClosed
	rec.Outcome = strPtr(req.Outcome)
	rec.UpdatedAt = formatTime(s.now())
	if err := s.saveTicket(rec); err != nil {
		internalError(w, "落盘工单失败："+err.Error())
		return
	}
	logs, err := s.listLogs(no)
	if err != nil {
		internalError(w, "读日志失败："+err.Error())
		return
	}
	s.writeDetail(w, rec, logs, http.StatusOK)
}

// POST /tickets/{no}/confirm — 客户确认：最新一条日志置 confirmed=true，
// 工单 outcome 定为已确认（覆盖旧值）。
func (s *Service) handleConfirm(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.authenticate(w, r); !ok {
		return
	}
	no, ok := pathNo(w, r)
	if !ok {
		return
	}
	rec, found, err := s.loadTicket(no)
	if err != nil {
		internalError(w, "读工单失败："+err.Error())
		return
	}
	if !found {
		notFound(w, "工单不存在")
		return
	}
	logs, err := s.listLogs(no)
	if err != nil {
		internalError(w, "读日志失败："+err.Error())
		return
	}
	if len(logs) == 0 {
		badRequest(w, "工单还没有工作日志，无法确认")
		return
	}
	latest := &logs[len(logs)-1]
	if !latest.Confirmed {
		latest.Confirmed = true
		if err := s.saveLog(no, *latest); err != nil {
			internalError(w, "落盘日志失败："+err.Error())
			return
		}
	}
	rec.Outcome = strPtr(OutcomeConfirmed)
	rec.UpdatedAt = formatTime(s.now())
	if err := s.saveTicket(rec); err != nil {
		internalError(w, "落盘工单失败："+err.Error())
		return
	}
	s.writeDetail(w, rec, logs, http.StatusOK)
}

// POST /tickets/{no}/decline — 客户不用了：outcome 定为客户不回。
func (s *Service) handleDecline(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.authenticate(w, r); !ok {
		return
	}
	no, ok := pathNo(w, r)
	if !ok {
		return
	}
	rec, found, err := s.loadTicket(no)
	if err != nil {
		internalError(w, "读工单失败："+err.Error())
		return
	}
	if !found {
		notFound(w, "工单不存在")
		return
	}
	rec.Outcome = strPtr(OutcomeNoReply)
	rec.UpdatedAt = formatTime(s.now())
	if err := s.saveTicket(rec); err != nil {
		internalError(w, "落盘工单失败："+err.Error())
		return
	}
	logs, err := s.listLogs(no)
	if err != nil {
		internalError(w, "读日志失败："+err.Error())
		return
	}
	s.writeDetail(w, rec, logs, http.StatusOK)
}
