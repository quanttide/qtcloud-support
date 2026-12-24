package blueprint

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"

	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/httpx"
)

// ---- 读面聚合口径 ----

// faqVisible 是 FAQ 对外口径：状态在位且已上架；published 字段缺失（旧对象）视为未上架。
func faqVisible(f faqObject) bool {
	return f.Status == "在位" && f.Published != nil && *f.Published
}

// loadFAQ 按 slug 读 faqs/<slug>.json；不存在或未满足可见口径时 found=false。
func (s *Service) loadFAQ(slug string, includeHidden bool) (faqObject, bool, error) {
	raw, found, err := s.Store.Get(faqKey(slug))
	if err != nil {
		return faqObject{}, false, err
	}
	if !found {
		return faqObject{}, false, nil
	}
	var f faqObject
	if err := json.Unmarshal(raw, &f); err != nil {
		return faqObject{}, false, fmt.Errorf("解析 %s 失败：%w", faqKey(slug), err)
	}
	if !includeHidden && !faqVisible(f) {
		return faqObject{}, false, nil
	}
	return f, true, nil
}

// nodeViewOf 把一个节点的挂载 slug 聚合为读面视图：
// faqs 按 slug 取（未上架带令牌才出）；tickets 由 faqs[].sources[].ref
// 且来源 type 为「工单日志」反查；gaps 取挂该节点且 status=open 的条目。
func (s *Service) nodeViewOf(n Node, gaps []Gap, includeHidden bool) (NodeView, error) {
	nv := NodeView{
		Node:    n.Node,
		Stage:   n.Stage,
		Lane:    n.Lane,
		Links:   append([]string{}, n.Links...),
		FAQs:    []FAQBrief{},
		Tickets: []string{},
		Gaps:    []GapBrief{},
	}
	seenFAQ := map[string]struct{}{}
	ticketSet := map[string]struct{}{}
	for _, slug := range n.Links {
		if _, seen := seenFAQ[slug]; seen {
			continue
		}
		f, ok, err := s.loadFAQ(slug, includeHidden)
		if err != nil {
			return NodeView{}, err
		}
		if !ok {
			continue
		}
		seenFAQ[slug] = struct{}{}
		nv.FAQs = append(nv.FAQs, FAQBrief{
			Slug:       slug,
			Question:   f.Question,
			Confidence: f.Confidence,
			UsageCount: f.UsageCount,
		})
		for _, src := range f.Sources {
			if src.Type != "工单日志" || src.Ref == "" {
				continue
			}
			if _, seen := ticketSet[src.Ref]; seen {
				continue
			}
			ticketSet[src.Ref] = struct{}{}
			nv.Tickets = append(nv.Tickets, src.Ref)
		}
	}
	sort.Slice(nv.FAQs, func(i, j int) bool { return nv.FAQs[i].Slug < nv.FAQs[j].Slug })
	sort.Strings(nv.Tickets)

	for _, g := range gaps {
		if g.Node != n.Node || g.Status != GapStatusOpen {
			continue
		}
		nv.Gaps = append(nv.Gaps, GapBrief{ID: g.ID, Kind: g.Kind, Status: g.Status})
	}
	sort.Slice(nv.Gaps, func(i, j int) bool { return nv.Gaps[i].ID < nv.Gaps[j].ID })
	return nv, nil
}

// includeHiddenFor 读面可见口径：不带 Authorization 只出「在位且已上架」；
// 带 Authorization 的内部视角不过滤。读面不校验令牌真假（写面才回查身份云）。
func includeHiddenFor(r *http.Request) bool {
	return strings.TrimSpace(r.Header.Get("Authorization")) != ""
}

func (s *Service) internal(w http.ResponseWriter, what string, err error) {
	internalError(w, what+": "+err.Error())
}

// handleGetBlueprint GET /blueprint：派生全景。
// ?view=journey 只留可见线上（customer / frontstage）且不吐缺口；
// ?stage= 按阶段切片；?lane= 按泳道过滤。
func (s *Service) handleGetBlueprint(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	view := q.Get("view")
	if view == "" {
		view = "service"
	}
	if view != "journey" && view != "service" {
		badRequest(w, "view 只能是 journey 或 service")
		return
	}
	lane := q.Get("lane")
	if lane != "" {
		if _, ok := laneIndex[lane]; !ok {
			badRequest(w, "lane 只能是 customer / frontstage / backstage / support")
			return
		}
	}
	stageFilter := q.Get("stage")
	includeHidden := includeHiddenFor(r)

	sk, err := s.loadSkeleton()
	if err != nil {
		s.internal(w, "读骨架失败", err)
		return
	}
	nodes, err := s.loadNodes()
	if err != nil {
		s.internal(w, "列举节点失败", err)
		return
	}
	rels, err := s.loadRelations()
	if err != nil {
		s.internal(w, "列举关系失败", err)
		return
	}
	gaps, err := s.loadGaps()
	if err != nil {
		s.internal(w, "列举缺口失败", err)
		return
	}

	views := make([]NodeView, 0, len(nodes))
	for _, n := range nodes {
		nv, err := s.nodeViewOf(n, gaps, includeHidden)
		if err != nil {
			s.internal(w, "聚合节点失败", err)
			return
		}
		views = append(views, nv)
	}
	sortNodeViews(sk, views)

	stages := append([]Stage{}, sk.Stages...)
	gapViews := append([]Gap{}, gaps...)

	if view == "journey" {
		kept := make([]NodeView, 0, len(views))
		for _, nv := range views {
			if nv.Lane == "customer" || nv.Lane == "frontstage" {
				kept = append(kept, nv)
			}
		}
		views = kept
		gapViews = []Gap{}
	}
	if stageFilter != "" {
		keptStages := make([]Stage, 0, 1)
		for _, st := range stages {
			if st.Stage == stageFilter {
				keptStages = append(keptStages, st)
			}
		}
		stages = keptStages

		keptNodes := make([]NodeView, 0, len(views))
		for _, nv := range views {
			if nv.Stage == stageFilter {
				keptNodes = append(keptNodes, nv)
			}
		}
		views = keptNodes

		keptGaps := make([]Gap, 0, len(gaps))
		for _, g := range gaps {
			if nodePrefixStage(g.Node) == stageFilter {
				keptGaps = append(keptGaps, g)
			}
		}
		gapViews = keptGaps
	}
	if lane != "" {
		kept := make([]NodeView, 0, len(views))
		for _, nv := range views {
			if nv.Lane == lane {
				kept = append(kept, nv)
			}
		}
		views = kept

		keptGaps := make([]Gap, 0, len(gapViews))
		for _, g := range gapViews {
			if g.Lane == lane {
				keptGaps = append(keptGaps, g)
			}
		}
		gapViews = keptGaps
	}

	// 关系按保留集合收敛：任一端点命中保留节点或保留阶段即保留。
	keptNodes := make(map[string]struct{}, len(views))
	for _, nv := range views {
		keptNodes[nv.Node] = struct{}{}
	}
	keptStages := make(map[string]struct{}, len(stages))
	for _, st := range stages {
		keptStages[st.Stage] = struct{}{}
	}
	relViews := make([]Relation, 0, len(rels))
	for _, rel := range rels {
		fromOK := endpointKept(rel.From, keptNodes, keptStages)
		toOK := endpointKept(rel.To, keptNodes, keptStages)
		if !fromOK && !toOK {
			continue
		}
		relViews = append(relViews, rel)
	}

	httpx.WriteJSON(w, http.StatusOK, BlueprintView{
		View:      view,
		Stages:    stages,
		Lanes:     emptyLanes(),
		Nodes:     views,
		Relations: relViews,
		Gaps:      gapViews,
	})
}

func endpointKept(ep string, nodes, stages map[string]struct{}) bool {
	if _, ok := nodes[ep]; ok {
		return true
	}
	_, ok := stages[ep]
	return ok
}

func nodePrefixStage(node string) string {
	if i := strings.IndexByte(node, '/'); i >= 0 {
		return node[:i]
	}
	return node
}

// handleGetMissing GET /blueprint/missing：未闭环（open）缺口清单。
// ?lane=knowledge 只出知识缺口，?lane=process 只出流程缺口；
// 传四条泳道之一则按缺口落位泳道过滤。
func (s *Service) handleGetMissing(w http.ResponseWriter, r *http.Request) {
	ql := r.URL.Query().Get("lane")
	var kindFilter, laneFilter string
	switch ql {
	case "":
	case "knowledge":
		kindFilter = GapKindKnowledge
	case "process":
		kindFilter = GapKindProcess
	default:
		if _, ok := laneIndex[ql]; ok {
			laneFilter = ql
		} else {
			badRequest(w, "lane 只能是 knowledge / process（或 customer / frontstage / backstage / support）")
			return
		}
	}

	gaps, err := s.loadGaps()
	if err != nil {
		s.internal(w, "列举缺口失败", err)
		return
	}
	out := make([]Gap, 0, len(gaps))
	for _, g := range gaps {
		if g.Status != GapStatusOpen {
			continue
		}
		if kindFilter != "" && g.Kind != kindFilter {
			continue
		}
		if laneFilter != "" && g.Lane != laneFilter {
			continue
		}
		out = append(out, g)
	}
	httpx.WriteJSON(w, http.StatusOK, MissingView{Lane: ql, Gaps: out})
}

// handleGetStage GET /blueprint/stages/{stage}：单阶段切片（四泳道 + 挂载 FAQ + 关联工单量）。
func (s *Service) handleGetStage(w http.ResponseWriter, r *http.Request) {
	stageID := r.PathValue("stage")

	sk, err := s.loadSkeleton()
	if err != nil {
		s.internal(w, "读骨架失败", err)
		return
	}
	stage, found := Stage{}, false
	for _, st := range sk.Stages {
		if st.Stage == stageID {
			stage, found = st, true
			break
		}
	}
	if !found {
		notFound(w, "阶段不存在")
		return
	}

	includeHidden := includeHiddenFor(r)
	nodes, err := s.loadNodes()
	if err != nil {
		s.internal(w, "读节点失败", err)
		return
	}
	gaps, err := s.loadGaps()
	if err != nil {
		s.internal(w, "读缺口失败", err)
		return
	}

	byLane := make(map[string][]NodeView, len(lanes))
	for _, l := range lanes {
		byLane[l] = []NodeView{}
	}
	views := make([]NodeView, 0)
	faqs := []FAQBrief{}
	seenFAQ := map[string]struct{}{}
	tickets := []string{}
	ticketSet := map[string]struct{}{}

	for _, n := range nodes {
		if n.Stage != stageID {
			continue
		}
		nv, err := s.nodeViewOf(n, gaps, includeHidden)
		if err != nil {
			s.internal(w, "聚合节点失败", err)
			return
		}
		views = append(views, nv)
		byLane[nv.Lane] = append(byLane[nv.Lane], nv)
		for _, f := range nv.FAQs {
			if _, seen := seenFAQ[f.Slug]; seen {
				continue
			}
			seenFAQ[f.Slug] = struct{}{}
			faqs = append(faqs, f)
		}
		for _, t := range nv.Tickets {
			if _, seen := ticketSet[t]; seen {
				continue
			}
			ticketSet[t] = struct{}{}
			tickets = append(tickets, t)
		}
	}
	sortNodeViews(sk, views)
	for l := range byLane {
		sortNodeViews(sk, byLane[l])
	}
	sort.Slice(faqs, func(i, j int) bool { return faqs[i].Slug < faqs[j].Slug })
	sort.Strings(tickets)

	httpx.WriteJSON(w, http.StatusOK, StageSlice{
		Stage:       stage,
		Lanes:       emptyLanes(),
		ByLane:      byLane,
		Nodes:       views,
		FAQs:        faqs,
		Tickets:     tickets,
		TicketCount: len(tickets),
	})
}

// handleGetNode GET /blueprint/nodes/{node...}：单节点坐标、挂载 FAQ、关联工单与缺口。
func (s *Service) handleGetNode(w http.ResponseWriter, r *http.Request) {
	nodeID := r.PathValue("node")
	if !nodeRe.MatchString(nodeID) {
		badRequest(w, "节点 id 格式不符（应为 <stage>/<slug>）")
		return
	}
	n, found, err := s.getNode(nodeID)
	if err != nil {
		s.internal(w, "读节点失败", err)
		return
	}
	if !found {
		notFound(w, "节点不存在")
		return
	}
	gaps, err := s.loadGaps()
	if err != nil {
		s.internal(w, "读缺口失败", err)
		return
	}
	nv, err := s.nodeViewOf(n, gaps, includeHiddenFor(r))
	if err != nil {
		s.internal(w, "聚合节点失败", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, nv)
}
