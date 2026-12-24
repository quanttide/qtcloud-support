// Package faqs 提供问答条目（FAQ）的 HTTP 处理器：快路入档、修订顶替与退位、
// 慢路 promote、上架与撤下。
//
// 路由（挂在 /faqs 下，路径不带 /api/v1 前缀）：
//
//	GET    /faqs                       列举。对外默认只出「在位且已上架」；带 Bearer + ?include=all 出全部
//	GET    /faqs/{slug}                单条在位版本（不给挑历史版本的读口）
//	POST   /faqs                       快路入档（写，要 Bearer），confidence=未确认、published=false
//	PUT    /faqs/{slug}                修订：旧版退位到 faqs/<slug>.retired/<version>.json，新版顶替
//	POST   /faqs/{slug}/promote        慢路：带工单日志来源，confidence 转已确认
//	POST   /faqs/{slug}/publish        上架（落 published_at）
//	POST   /faqs/{slug}/unpublish      撤下
//
// 对象键：在位 faqs/<slug>.json；退位旧版 faqs/<slug>.retired/<版本号>.json。
// 任何时刻只有一份在位；usage_count 只读，不提供任何写入入口。
package faqs

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"

	"github.com/quanttide/qtcloud-support-provider/internal/store"
)

// 领域枚举，取值与 docs/api-references/provider.md 第 5 节逐字一致。
const (
	ConfidenceUnconfirmed = "未确认"
	ConfidenceConfirmed   = "已确认"

	StatusActive  = "在位"
	StatusRetired = "退位"

	// SourceTypeTicketLog 是慢路 promote 必须带上的来源类型（客户确认过的工单日志）。
	SourceTypeTicketLog = "工单日志"
)

const (
	faqsPrefix = "faqs/"
)

var slugPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// Condition 是适用条件分叉：默认答案放 answer，命中 when 时按本条 answer 覆盖。
type Condition struct {
	When   string `json:"when"`
	Answer string `json:"answer"`
}

// Source 是一条来源（渠道、工单日志等）。
type Source struct {
	Type string `json:"type"`
	Ref  string `json:"ref"`
	At   string `json:"at"`
}

// FAQ 是问答条目模型（字段口径见 provider.md 第 5 节）。
type FAQ struct {
	Slug          string      `json:"slug"`
	Question      string      `json:"question"`
	Answer        string      `json:"answer"`
	Conditions    []Condition `json:"conditions"`
	Basis         string      `json:"basis"`
	Sources       []Source    `json:"sources"`
	Confidence    string      `json:"confidence"`
	Status        string      `json:"status"`
	Version       int         `json:"version"`
	Published     bool        `json:"published"`
	PublishedAt   string      `json:"published_at,omitempty"`
	UsageCount    int         `json:"usage_count"`
	BlueprintNode string      `json:"blueprint_node,omitempty"`
}

// Service 是问答资源的处理器集合。Store/Auth 公开供装配使用，Now 可注入测试时钟。
type Service struct {
	Store store.Store
	Auth  *identity.Client
	Now   func() time.Time
}

// New 构造 Service；Now 默认 time.Now。
func New(st store.Store, auth *identity.Client) *Service {
	return &Service{Store: st, Auth: auth, Now: time.Now}
}

// Routes 注册 /faqs 下的全部路由。
func (s *Service) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /faqs", s.handleList)
	mux.HandleFunc("GET /faqs/{slug}", s.handleGet)
	mux.HandleFunc("POST /faqs", s.handleCreate)
	mux.HandleFunc("PUT /faqs/{slug}", s.handleUpdate)
	mux.HandleFunc("POST /faqs/{slug}/promote", s.handlePromote)
	mux.HandleFunc("POST /faqs/{slug}/publish", s.handlePublish)
	mux.HandleFunc("POST /faqs/{slug}/unpublish", s.handleUnpublish)
}

func liveKey(slug string) string {
	return faqsPrefix + slug + ".json"
}

func retiredKey(slug string, version int) string {
	return fmt.Sprintf("%s%s.retired/%d.json", faqsPrefix, slug, version)
}

func validSlug(slug string) bool {
	return slugPattern.MatchString(slug)
}

func (s *Service) nowString() string {
	if s.Now != nil {
		return s.Now().UTC().Format(time.RFC3339)
	}
	return time.Now().UTC().Format(time.RFC3339)
}

// requireAuth 走身份云回查令牌；失败直接写身份云错误码（401/502），返回 false。
func (s *Service) requireAuth(w http.ResponseWriter, r *http.Request) bool {
	if s.Auth == nil {
		badGateway(w, identity.CodeAuthUpstreamDown, "身份云暂时不可用，请稍后重试")
		return false
	}
	if _, err := s.Auth.UserInfo(r.Context(), r.Header.Get("Authorization")); err != nil {
		identity.WriteHTTPError(w, err)
		return false
	}
	return true
}

func (s *Service) load(slug string) (*FAQ, bool, error) {
	raw, found, err := s.Store.Get(liveKey(slug))
	if err != nil {
		return nil, false, fmt.Errorf("读问答 %s：%w", slug, err)
	}
	if !found {
		return nil, false, nil
	}
	var f FAQ
	if err := json.Unmarshal(raw, &f); err != nil {
		return nil, false, fmt.Errorf("解析问答 %s：%w", slug, err)
	}
	return &f, true, nil
}

// loadActive 只在位版本算找到；退位记录不可经读口取出。
func (s *Service) loadActive(slug string) (*FAQ, bool, error) {
	f, found, err := s.load(slug)
	if err != nil || !found {
		return nil, found, err
	}
	if f.Status != StatusActive {
		return nil, false, nil
	}
	return f, true, nil
}

func (s *Service) save(key string, f *FAQ) error {
	raw, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return fmt.Errorf("编码问答: %w", err)
	}
	raw = append(raw, '\n')
	if err := s.Store.Put(key, raw); err != nil {
		return fmt.Errorf("写问答 %s：%w", key, err)
	}
	return nil
}

// listAll 读全部在位对象；跳过 .retired/ 下的退位旧版与目录占位对象。
func (s *Service) listAll() ([]FAQ, error) {
	objs, err := s.Store.List(faqsPrefix)
	if err != nil {
		return nil, fmt.Errorf("列举问答：%w", err)
	}
	items := make([]FAQ, 0, len(objs))
	for _, obj := range objs {
		if !isLiveKey(obj.Key) {
			continue
		}
		raw, found, err := s.Store.Get(obj.Key)
		if err != nil {
			return nil, fmt.Errorf("读问答 %s：%w", obj.Key, err)
		}
		if !found {
			continue
		}
		var f FAQ
		if err := json.Unmarshal(raw, &f); err != nil {
			return nil, fmt.Errorf("解析问答 %s：%w", obj.Key, err)
		}
		items = append(items, f)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Slug < items[j].Slug })
	return items, nil
}

// isLiveKey 只认 faqs/<slug>.json，排除 faqs/<slug>.retired/ 与目录键。
func isLiveKey(key string) bool {
	rest, ok := strings.CutPrefix(key, faqsPrefix)
	if !ok {
		return false
	}
	if strings.HasSuffix(rest, "/") || strings.Contains(rest, "/") {
		return false
	}
	if !strings.HasSuffix(rest, ".json") {
		return false
	}
	return len(rest) > len(".json")
}

func normalizeConditions(in []Condition) []Condition {
	if len(in) == 0 {
		return []Condition{}
	}
	out := make([]Condition, len(in))
	copy(out, in)
	return out
}

func normalizeSources(in []Source) []Source {
	if len(in) == 0 {
		return []Source{}
	}
	out := make([]Source, len(in))
	copy(out, in)
	return out
}

func validateConditions(in []Condition) string {
	for _, c := range in {
		if strings.TrimSpace(c.When) == "" || strings.TrimSpace(c.Answer) == "" {
			return "conditions 每项须有 when 与 answer"
		}
	}
	return ""
}

func validateSources(in []Source) string {
	for _, src := range in {
		if strings.TrimSpace(src.Type) == "" || strings.TrimSpace(src.Ref) == "" {
			return "sources 每项须有 type 与 ref"
		}
	}
	return ""
}

// GET /faqs — 列举。对外默认只出在位且已上架；带 Bearer + ?include=all 出全部。
func (s *Service) handleList(w http.ResponseWriter, r *http.Request) {
	include := r.URL.Query().Get("include")
	internal := false
	switch include {
	case "":
	case "all":
		if !s.requireAuth(w, r) {
			return
		}
		internal = true
	default:
		badRequest(w, "include 只支持 all")
		return
	}

	items, err := s.listAll()
	if err != nil {
		internalError(w, "存储读写失败")
		return
	}
	out := make([]FAQ, 0, len(items))
	for _, f := range items {
		if !internal && (f.Status != StatusActive || !f.Published) {
			continue
		}
		out = append(out, f)
	}
	writeJSON(w, out, http.StatusOK)
}

// GET /faqs/{slug} — 单条在位版本；退位旧版不可读，不存在 404。
func (s *Service) handleGet(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if !validSlug(slug) {
		badRequest(w, "slug 不合规：仅允许 [a-z0-9][a-z0-9-]*")
		return
	}
	f, found, err := s.loadActive(slug)
	if err != nil {
		internalError(w, "存储读写失败")
		return
	}
	if !found {
		notFound(w, "问答不存在")
		return
	}
	writeJSON(w, f, http.StatusOK)
}

type createRequest struct {
	Slug       string      `json:"slug"`
	Question   string      `json:"question"`
	Answer     string      `json:"answer"`
	Conditions []Condition `json:"conditions"`
	Basis      string      `json:"basis"`
	Sources    []Source    `json:"sources"`
}

// POST /faqs — 快路入档：confidence=未确认、published=false、version=1、usage_count=0。
func (s *Service) handleCreate(w http.ResponseWriter, r *http.Request) {
	if !s.requireAuth(w, r) {
		return
	}
	var req createRequest
	if err := decodeJSON(r, &req); err != nil {
		badRequest(w, "请求体不合法："+err.Error())
		return
	}
	if !validSlug(req.Slug) {
		badRequest(w, "slug 不合规：仅允许 [a-z0-9][a-z0-9-]*")
		return
	}
	if strings.TrimSpace(req.Question) == "" {
		badRequest(w, "question 不能为空")
		return
	}
	if strings.TrimSpace(req.Answer) == "" {
		badRequest(w, "answer 不能为空")
		return
	}
	if msg := validateConditions(req.Conditions); msg != "" {
		badRequest(w, msg)
		return
	}
	if msg := validateSources(req.Sources); msg != "" {
		badRequest(w, msg)
		return
	}

	existing, found, err := s.load(req.Slug)
	if err != nil {
		internalError(w, "存储读写失败")
		return
	}
	if found && existing.Status == StatusActive {
		conflict(w, "同名 slug 仍在位，不能重复入档；修订请用 PUT /faqs/{slug}")
		return
	}

	f := &FAQ{
		Slug:       req.Slug,
		Question:   req.Question,
		Answer:     req.Answer,
		Conditions: normalizeConditions(req.Conditions),
		Basis:      req.Basis,
		Sources:    normalizeSources(req.Sources),
		Confidence: ConfidenceUnconfirmed,
		Status:     StatusActive,
		Version:    1,
		Published:  false,
		UsageCount: 0,
	}
	if err := s.save(liveKey(f.Slug), f); err != nil {
		internalError(w, "存储读写失败")
		return
	}
	writeJSON(w, f, http.StatusCreated)
}

// revisionRequest 是 PUT 的整份替代表单；slug 允许缺省，带上时必须与路径一致。
type revisionRequest struct {
	Slug       string      `json:"slug"`
	Question   string      `json:"question"`
	Answer     string      `json:"answer"`
	Conditions []Condition `json:"conditions"`
	Basis      string      `json:"basis"`
	Sources    []Source    `json:"sources"`
}

// PUT /faqs/{slug} — 修订：旧版退位落 retired/<version>.json，新版 version+1 顶替。
// confidence / published / published_at / usage_count / blueprint_node 不由 PUT 改动。
func (s *Service) handleUpdate(w http.ResponseWriter, r *http.Request) {
	if !s.requireAuth(w, r) {
		return
	}
	slug := r.PathValue("slug")
	if !validSlug(slug) {
		badRequest(w, "slug 不合规：仅允许 [a-z0-9][a-z0-9-]*")
		return
	}
	var req revisionRequest
	if err := decodeJSON(r, &req); err != nil {
		badRequest(w, "请求体不合法："+err.Error())
		return
	}
	if req.Slug != "" && req.Slug != slug {
		badRequest(w, "请求体 slug 与路径不一致")
		return
	}
	if strings.TrimSpace(req.Question) == "" {
		badRequest(w, "question 不能为空")
		return
	}
	if strings.TrimSpace(req.Answer) == "" {
		badRequest(w, "answer 不能为空")
		return
	}
	if msg := validateConditions(req.Conditions); msg != "" {
		badRequest(w, msg)
		return
	}
	if msg := validateSources(req.Sources); msg != "" {
		badRequest(w, msg)
		return
	}

	cur, found, err := s.loadActive(slug)
	if err != nil {
		internalError(w, "存储读写失败")
		return
	}
	if !found {
		notFound(w, "问答不存在")
		return
	}

	old := *cur
	old.Conditions = normalizeConditions(old.Conditions)
	old.Sources = normalizeSources(old.Sources)
	old.Status = StatusRetired
	if err := s.save(retiredKey(slug, cur.Version), &old); err != nil {
		internalError(w, "存储读写失败")
		return
	}

	next := &FAQ{
		Slug:          slug,
		Question:      req.Question,
		Answer:        req.Answer,
		Conditions:    normalizeConditions(req.Conditions),
		Basis:         req.Basis,
		Sources:       normalizeSources(req.Sources),
		Confidence:    cur.Confidence,
		Status:        StatusActive,
		Version:       cur.Version + 1,
		Published:     cur.Published,
		PublishedAt:   cur.PublishedAt,
		UsageCount:    cur.UsageCount,
		BlueprintNode: cur.BlueprintNode,
	}
	if err := s.save(liveKey(slug), next); err != nil {
		internalError(w, "存储读写失败")
		return
	}
	writeJSON(w, next, http.StatusOK)
}

type promoteRequest struct {
	Sources    []Source     `json:"sources"`
	Question   *string      `json:"question"`
	Answer     *string      `json:"answer"`
	Basis      *string      `json:"basis"`
	Conditions *[]Condition `json:"conditions"`
}

// POST /faqs/{slug}/promote — 慢路：sources 必须含至少一条「工单日志」来源；
// confidence 转已确认，可选同时改 question/answer/basis/conditions（缺省不动原值）。
func (s *Service) handlePromote(w http.ResponseWriter, r *http.Request) {
	if !s.requireAuth(w, r) {
		return
	}
	slug := r.PathValue("slug")
	if !validSlug(slug) {
		badRequest(w, "slug 不合规：仅允许 [a-z0-9][a-z0-9-]*")
		return
	}
	var req promoteRequest
	if err := decodeJSON(r, &req); err != nil {
		badRequest(w, "请求体不合法："+err.Error())
		return
	}
	if msg := validateSources(req.Sources); msg != "" {
		badRequest(w, msg)
		return
	}
	hasTicketLog := false
	for _, src := range req.Sources {
		if src.Type == SourceTypeTicketLog {
			hasTicketLog = true
			break
		}
	}
	if !hasTicketLog {
		badRequest(w, "promote 的 sources 必须含至少一条 type=工单日志 的来源")
		return
	}
	if req.Question != nil && strings.TrimSpace(*req.Question) == "" {
		badRequest(w, "question 不能为空")
		return
	}
	if req.Answer != nil && strings.TrimSpace(*req.Answer) == "" {
		badRequest(w, "answer 不能为空")
		return
	}
	if req.Conditions != nil {
		if msg := validateConditions(*req.Conditions); msg != "" {
			badRequest(w, msg)
			return
		}
	}

	cur, found, err := s.loadActive(slug)
	if err != nil {
		internalError(w, "存储读写失败")
		return
	}
	if !found {
		notFound(w, "问答不存在")
		return
	}

	if req.Question != nil {
		cur.Question = *req.Question
	}
	if req.Answer != nil {
		cur.Answer = *req.Answer
	}
	if req.Basis != nil {
		cur.Basis = *req.Basis
	}
	if req.Conditions != nil {
		cur.Conditions = normalizeConditions(*req.Conditions)
	} else {
		cur.Conditions = normalizeConditions(cur.Conditions)
	}
	merged := normalizeSources(cur.Sources)
	for _, src := range req.Sources {
		if !containsSource(merged, src) {
			merged = append(merged, src)
		}
	}
	cur.Sources = merged
	cur.Confidence = ConfidenceConfirmed
	cur.Status = StatusActive
	if err := s.save(liveKey(slug), cur); err != nil {
		internalError(w, "存储读写失败")
		return
	}
	writeJSON(w, cur, http.StatusOK)
}

func containsSource(list []Source, src Source) bool {
	for _, it := range list {
		if it == src {
			return true
		}
	}
	return false
}

// POST /faqs/{slug}/publish — 上架：published=true，落 published_at。
func (s *Service) handlePublish(w http.ResponseWriter, r *http.Request) {
	if !s.requireAuth(w, r) {
		return
	}
	slug := r.PathValue("slug")
	if !validSlug(slug) {
		badRequest(w, "slug 不合规：仅允许 [a-z0-9][a-z0-9-]*")
		return
	}
	cur, found, err := s.loadActive(slug)
	if err != nil {
		internalError(w, "存储读写失败")
		return
	}
	if !found {
		notFound(w, "问答不存在")
		return
	}
	if !cur.Published || cur.PublishedAt == "" {
		cur.Published = true
		cur.PublishedAt = s.nowString()
	}
	if err := s.save(liveKey(slug), cur); err != nil {
		internalError(w, "存储读写失败")
		return
	}
	writeJSON(w, cur, http.StatusOK)
}

// POST /faqs/{slug}/unpublish — 撤下：published=false。
func (s *Service) handleUnpublish(w http.ResponseWriter, r *http.Request) {
	if !s.requireAuth(w, r) {
		return
	}
	slug := r.PathValue("slug")
	if !validSlug(slug) {
		badRequest(w, "slug 不合规：仅允许 [a-z0-9][a-z0-9-]*")
		return
	}
	cur, found, err := s.loadActive(slug)
	if err != nil {
		internalError(w, "存储读写失败")
		return
	}
	if !found {
		notFound(w, "问答不存在")
		return
	}
	cur.Published = false
	cur.PublishedAt = ""
	if err := s.save(liveKey(slug), cur); err != nil {
		internalError(w, "存储读写失败")
		return
	}
	writeJSON(w, cur, http.StatusOK)
}
