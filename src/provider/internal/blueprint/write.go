package blueprint

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/httpx"
)

// ---- 维护接口共用小工具 ----

func decodeBody(w http.ResponseWriter, r *http.Request, dst any) bool {
	if err := decodeJSON(r, dst); err != nil {
		badRequest(w, "请求体不合法："+err.Error())
		return false
	}
	return true
}

// dedupeSlugs 校验 slug 格式并去重（保序）。
func dedupeSlugs(slugs []string) ([]string, error) {
	out := make([]string, 0, len(slugs))
	seen := map[string]struct{}{}
	for _, s := range slugs {
		if !slugRe.MatchString(s) {
			return nil, fmt.Errorf("slug 格式不符：%q（仅允许 [a-z0-9][a-z0-9-]*）", s)
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out, nil
}

// linksAllowedInLane 是问答挂载的泳道规则：FAQ 只能挂 frontstage / backstage。
func linksAllowedInLane(lane string) bool {
	return lane == "frontstage" || lane == "backstage"
}

func (s *Service) findStage(sk Skeleton, stageID string) (int, bool) {
	for i, st := range sk.Stages {
		if st.Stage == stageID {
			return i, true
		}
	}
	return -1, false
}

// ---- 阶段 ----

type createStageRequest struct {
	Stage string `json:"stage"`
	Title string `json:"title"`
	Order int    `json:"order"`
}

func (s *Service) handleCreateStage(w http.ResponseWriter, r *http.Request) {
	var req createStageRequest
	if !decodeBody(w, r, &req) {
		return
	}
	if !stageRe.MatchString(req.Stage) {
		badRequest(w, "stage 格式不符（仅允许 [a-z][a-z0-9-]*）")
		return
	}
	if strings.TrimSpace(req.Title) == "" {
		badRequest(w, "title 不能为空")
		return
	}
	if req.Order < 0 {
		badRequest(w, "order 必须为正整数")
		return
	}

	sk, err := s.loadSkeleton()
	if err != nil {
		internalError(w, "读骨架失败："+err.Error())
		return
	}
	if _, exists := s.findStage(sk, req.Stage); exists {
		conflict(w, "阶段已存在")
		return
	}
	if req.Order == 0 {
		maxOrder := 0
		for _, st := range sk.Stages {
			if st.Order > maxOrder {
				maxOrder = st.Order
			}
		}
		req.Order = maxOrder + 1
	}
	sk.Stages = append(sk.Stages, Stage{Stage: req.Stage, Title: req.Title, Order: req.Order})
	sortStages(sk.Stages)
	renumberStages(sk.Stages)
	if err := s.saveSkeleton(sk); err != nil {
		internalError(w, "写骨架失败："+err.Error())
		return
	}
	idx, _ := s.findStage(sk, req.Stage)
	httpx.WriteJSON(w, http.StatusCreated, sk.Stages[idx])
}

type updateStageRequest struct {
	Title *string `json:"title"`
	Order *int    `json:"order"`
}

func (s *Service) handleUpdateStage(w http.ResponseWriter, r *http.Request) {
	stageID := r.PathValue("stage")
	var req updateStageRequest
	if !decodeBody(w, r, &req) {
		return
	}

	sk, err := s.loadSkeleton()
	if err != nil {
		internalError(w, "读骨架失败："+err.Error())
		return
	}
	idx, exists := s.findStage(sk, stageID)
	if !exists {
		notFound(w, "阶段不存在")
		return
	}
	if req.Title != nil {
		if strings.TrimSpace(*req.Title) == "" {
			badRequest(w, "title 不能为空")
			return
		}
		sk.Stages[idx].Title = *req.Title
	}
	if req.Order != nil {
		if *req.Order < 1 {
			badRequest(w, "order 必须为正整数")
			return
		}
		sk.Stages[idx].Order = *req.Order
	}
	sortStages(sk.Stages)
	renumberStages(sk.Stages)
	if err := s.saveSkeleton(sk); err != nil {
		internalError(w, "写骨架失败："+err.Error())
		return
	}
	idx, _ = s.findStage(sk, stageID)
	httpx.WriteJSON(w, http.StatusOK, sk.Stages[idx])
}

type moveStageRequest struct {
	Order int `json:"order"`
}

// handleMoveStage POST /blueprint/stages/{stage}/move：把阶段挪到新位置（1 起），
// 其余阶段顺移，重排后 order 仍为唯一 1..n。
func (s *Service) handleMoveStage(w http.ResponseWriter, r *http.Request) {
	stageID := r.PathValue("stage")
	var req moveStageRequest
	if !decodeBody(w, r, &req) {
		return
	}
	if req.Order < 1 {
		badRequest(w, "order 必须为正整数（1 起）")
		return
	}

	sk, err := s.loadSkeleton()
	if err != nil {
		internalError(w, "读骨架失败："+err.Error())
		return
	}
	idx, exists := s.findStage(sk, stageID)
	if !exists {
		notFound(w, "阶段不存在")
		return
	}
	moved := sk.Stages[idx]
	rest := make([]Stage, 0, len(sk.Stages)-1)
	rest = append(rest, sk.Stages[:idx]...)
	rest = append(rest, sk.Stages[idx+1:]...)

	pos := req.Order - 1
	if pos > len(rest) {
		pos = len(rest)
	}
	ordered := make([]Stage, 0, len(sk.Stages))
	ordered = append(ordered, rest[:pos]...)
	ordered = append(ordered, moved)
	ordered = append(ordered, rest[pos:]...)
	renumberStages(ordered)
	sk.Stages = ordered
	if err := s.saveSkeleton(sk); err != nil {
		internalError(w, "写骨架失败："+err.Error())
		return
	}
	idx, _ = s.findStage(sk, stageID)
	httpx.WriteJSON(w, http.StatusOK, sk.Stages[idx])
}

// ---- 节点 ----

type createNodeRequest struct {
	Node  string   `json:"node"`
	Stage string   `json:"stage"`
	Lane  string   `json:"lane"`
	Links []string `json:"links"`
}

func (s *Service) handleCreateNode(w http.ResponseWriter, r *http.Request) {
	var req createNodeRequest
	if !decodeBody(w, r, &req) {
		return
	}
	if !nodeRe.MatchString(req.Node) {
		badRequest(w, "node 格式不符（应为 <stage>/<slug>）")
		return
	}
	prefixStage := nodePrefixStage(req.Node)
	if req.Stage == "" {
		req.Stage = prefixStage
	}
	if req.Stage != prefixStage {
		badRequest(w, "stage 与 node 的阶段前缀不一致")
		return
	}
	if _, ok := laneIndex[req.Lane]; !ok {
		badRequest(w, "lane 只能是 customer / frontstage / backstage / support")
		return
	}
	links, err := dedupeSlugs(req.Links)
	if err != nil {
		badRequest(w, err.Error())
		return
	}
	if len(links) > 0 && !linksAllowedInLane(req.Lane) {
		badRequest(w, "FAQ 只能挂载到 frontstage / backstage 泳道")
		return
	}

	_, found, err := s.getNode(req.Node)
	if err != nil {
		internalError(w, "读节点失败："+err.Error())
		return
	}
	if found {
		conflict(w, "节点已存在")
		return
	}
	n := Node{Node: req.Node, Stage: req.Stage, Lane: req.Lane, Links: links}
	if err := s.putNode(n); err != nil {
		internalError(w, "写节点失败："+err.Error())
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, n)
}

type updateNodeRequest struct {
	Stage *string   `json:"stage"`
	Lane  *string   `json:"lane"`
	Links *[]string `json:"links"`
}

func (s *Service) handleUpdateNode(w http.ResponseWriter, r *http.Request) {
	nodeID := r.PathValue("node")
	if !nodeRe.MatchString(nodeID) {
		badRequest(w, "节点 id 格式不符（应为 <stage>/<slug>）")
		return
	}
	var req updateNodeRequest
	if !decodeBody(w, r, &req) {
		return
	}
	n, found, err := s.getNode(nodeID)
	if err != nil {
		internalError(w, "读节点失败："+err.Error())
		return
	}
	if !found {
		notFound(w, "节点不存在")
		return
	}
	if req.Stage != nil && *req.Stage != nodePrefixStage(nodeID) {
		badRequest(w, "stage 与 node 的阶段前缀不一致")
		return
	}
	if req.Lane != nil {
		if _, ok := laneIndex[*req.Lane]; !ok {
			badRequest(w, "lane 只能是 customer / frontstage / backstage / support")
			return
		}
		n.Lane = *req.Lane
	}
	if req.Links != nil {
		raw := *req.Links
		if raw == nil {
			raw = []string{}
		}
		links, err := dedupeSlugs(raw)
		if err != nil {
			badRequest(w, err.Error())
			return
		}
		n.Links = links
	}
	if len(n.Links) > 0 && !linksAllowedInLane(n.Lane) {
		badRequest(w, "FAQ 只能挂载到 frontstage / backstage 泳道")
		return
	}
	if err := s.putNode(n); err != nil {
		internalError(w, "写节点失败："+err.Error())
		return
	}
	httpx.WriteJSON(w, http.StatusOK, n)
}

// handlePostNodeCatchall 承接 POST /blueprint/nodes/{node...}：
// 只有 <stage>/<slug>/link 这一个合法形状（挂载问答），其余 404。
func (s *Service) handlePostNodeCatchall(w http.ResponseWriter, r *http.Request) {
	rest := r.PathValue("node")
	if strings.HasSuffix(rest, "/link") {
		nodeID := strings.TrimSuffix(rest, "/link")
		if nodeRe.MatchString(nodeID) {
			s.handleLink(w, r, nodeID)
			return
		}
	}
	notFound(w, "没有这个蓝图端点")
}

type linkRequest struct {
	Slug string `json:"slug"`
}

func (s *Service) handleLink(w http.ResponseWriter, r *http.Request, nodeID string) {
	var req linkRequest
	if !decodeBody(w, r, &req) {
		return
	}
	if !slugRe.MatchString(req.Slug) {
		badRequest(w, "slug 格式不符（仅允许 [a-z0-9][a-z0-9-]*）")
		return
	}
	n, found, err := s.getNode(nodeID)
	if err != nil {
		internalError(w, "读节点失败："+err.Error())
		return
	}
	if !found {
		notFound(w, "节点不存在")
		return
	}
	if !linksAllowedInLane(n.Lane) {
		badRequest(w, "FAQ 只能挂载到 frontstage / backstage 泳道")
		return
	}
	for _, existing := range n.Links {
		if existing == req.Slug {
			httpx.WriteJSON(w, http.StatusOK, n)
			return
		}
	}
	n.Links = append(n.Links, req.Slug)
	if err := s.putNode(n); err != nil {
		internalError(w, "写节点失败："+err.Error())
		return
	}
	httpx.WriteJSON(w, http.StatusOK, n)
}

// handleDeleteNodeOrUnlink 承接 DELETE /blueprint/nodes/{node...}：
// 形状 <stage>/<slug>/link/<slug> 是解挂，其余 <stage>/<slug> 是删节点。
func (s *Service) handleDeleteNodeOrUnlink(w http.ResponseWriter, r *http.Request) {
	rest := r.PathValue("node")
	if nodeID, slug, ok := splitUnlink(rest); ok {
		s.handleUnlink(w, r, nodeID, slug)
		return
	}
	if !nodeRe.MatchString(rest) {
		badRequest(w, "节点 id 格式不符（应为 <stage>/<slug>）")
		return
	}
	_, found, err := s.getNode(rest)
	if err != nil {
		internalError(w, "读节点失败："+err.Error())
		return
	}
	if !found {
		notFound(w, "节点不存在")
		return
	}
	if err := s.Store.Delete(nodeKey(rest)); err != nil {
		internalError(w, "删节点失败："+err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func splitUnlink(rest string) (nodeID, slug string, ok bool) {
	const marker = "/link/"
	i := strings.LastIndex(rest, marker)
	if i < 0 {
		return "", "", false
	}
	return rest[:i], rest[i+len(marker):], true
}

func (s *Service) handleUnlink(w http.ResponseWriter, r *http.Request, nodeID, slug string) {
	if !nodeRe.MatchString(nodeID) {
		badRequest(w, "节点 id 格式不符（应为 <stage>/<slug>）")
		return
	}
	if !slugRe.MatchString(slug) {
		badRequest(w, "slug 格式不符（仅允许 [a-z0-9][a-z0-9-]*）")
		return
	}
	n, found, err := s.getNode(nodeID)
	if err != nil {
		internalError(w, "读节点失败："+err.Error())
		return
	}
	if !found {
		notFound(w, "节点不存在")
		return
	}
	links := make([]string, 0, len(n.Links))
	for _, existing := range n.Links {
		if existing == slug {
			continue
		}
		links = append(links, existing)
	}
	n.Links = links
	if err := s.putNode(n); err != nil {
		internalError(w, "写节点失败："+err.Error())
		return
	}
	httpx.WriteJSON(w, http.StatusOK, n)
}

// ---- 关系 ----

type createRelationRequest struct {
	Type string `json:"type"`
	From string `json:"from"`
	To   string `json:"to"`
}

func validEndpoint(ep string) bool {
	return stageRe.MatchString(ep) || nodeRe.MatchString(ep)
}

func (s *Service) handleCreateRelation(w http.ResponseWriter, r *http.Request) {
	var req createRelationRequest
	if !decodeBody(w, r, &req) {
		return
	}
	if req.Type != RelationHierarchy && req.Type != RelationSequence {
		badRequest(w, "type 只能是 hierarchy 或 sequence")
		return
	}
	if req.From == "" || req.To == "" {
		badRequest(w, "from 与 to 不能为空")
		return
	}
	if !validEndpoint(req.From) || !validEndpoint(req.To) {
		badRequest(w, "from / to 须为阶段 id 或节点 id（<stage>/<slug>）")
		return
	}

	id, err := s.nextID(relationsPrefix, "rel", func(i int) string { return relationKey(fmt.Sprintf("rel-%d", i)) })
	if err != nil {
		internalError(w, "发号失败："+err.Error())
		return
	}
	rel := Relation{ID: id, Type: req.Type, From: req.From, To: req.To}
	raw, err := json.MarshalIndent(rel, "", "  ")
	if err != nil {
		internalError(w, "编码关系失败："+err.Error())
		return
	}
	if err := s.Store.Put(relationKey(id), raw); err != nil {
		internalError(w, "写关系失败："+err.Error())
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, rel)
}

func (s *Service) handleDeleteRelation(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	key := relationKey(id)
	raw, found, err := s.Store.Get(key)
	if err != nil {
		internalError(w, "读关系失败："+err.Error())
		return
	}
	if !found || len(raw) == 0 {
		notFound(w, "关系不存在")
		return
	}
	if err := s.Store.Delete(key); err != nil {
		internalError(w, "删关系失败："+err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---- 缺口 ----

type createGapRequest struct {
	Node     string `json:"node"`
	Lane     string `json:"lane"`
	Kind     string `json:"kind"`
	Question string `json:"question"`
}

func (s *Service) handleCreateGap(w http.ResponseWriter, r *http.Request) {
	var req createGapRequest
	if !decodeBody(w, r, &req) {
		return
	}
	if !nodeRe.MatchString(req.Node) {
		badRequest(w, "node 格式不符（应为 <stage>/<slug>）")
		return
	}
	if req.Lane != "backstage" && req.Lane != "support" {
		badRequest(w, "缺口只能落后台与支撑泳道（backstage / support）")
		return
	}
	switch req.Kind {
	case GapKindKnowledge, GapKindProcess, GapKindPeople:
	default:
		badRequest(w, "kind 只能是 知识 / 流程 / 人")
		return
	}
	if strings.TrimSpace(req.Question) == "" {
		badRequest(w, "question 不能为空")
		return
	}

	id, err := s.nextID(gapsPrefix, "gap", func(i int) string { return gapKey(fmt.Sprintf("gap-%d", i)) })
	if err != nil {
		internalError(w, "发号失败："+err.Error())
		return
	}
	now := s.now()
	g := Gap{
		ID:        id,
		Node:      req.Node,
		Lane:      req.Lane,
		Kind:      req.Kind,
		Question:  req.Question,
		Status:    GapStatusOpen,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.putGap(g); err != nil {
		internalError(w, "写缺口失败："+err.Error())
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, g)
}

func (s *Service) putGap(g Gap) error {
	raw, err := json.MarshalIndent(g, "", "  ")
	if err != nil {
		return fmt.Errorf("编码缺口失败：%w", err)
	}
	return s.Store.Put(gapKey(g.ID), raw)
}

func (s *Service) loadGap(id string) (Gap, bool, error) {
	raw, found, err := s.Store.Get(gapKey(id))
	if err != nil || !found {
		return Gap{}, found, err
	}
	var g Gap
	if err := json.Unmarshal(raw, &g); err != nil {
		return Gap{}, false, fmt.Errorf("解析 %s 失败：%w", gapKey(id), err)
	}
	if g.ID == "" {
		g.ID = id
	}
	return g, true, nil
}

// setGapStatus 是缺口的 resolve / reopen 状态流转（非只增不改）。
func (s *Service) setGapStatus(w http.ResponseWriter, r *http.Request, status string) {
	id := r.PathValue("id")
	g, found, err := s.loadGap(id)
	if err != nil {
		internalError(w, "读缺口失败："+err.Error())
		return
	}
	if !found {
		notFound(w, "缺口不存在")
		return
	}
	g.Status = status
	g.UpdatedAt = s.now()
	if err := s.putGap(g); err != nil {
		internalError(w, "写缺口失败："+err.Error())
		return
	}
	httpx.WriteJSON(w, http.StatusOK, g)
}

func (s *Service) handleResolveGap(w http.ResponseWriter, r *http.Request) {
	s.setGapStatus(w, r, GapStatusResolved)
}

func (s *Service) handleReopenGap(w http.ResponseWriter, r *http.Request) {
	s.setGapStatus(w, r, GapStatusOpen)
}
