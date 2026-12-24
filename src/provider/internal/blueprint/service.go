package blueprint

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/httpx"

	"github.com/quanttide/qtcloud-support-provider/internal/store"
)

// 对象键布局（docs/api-references/provider.md 6.4）。
const (
	skeletonKey     = "blueprint/skeleton.json"
	nodesPrefix     = "blueprint/nodes/"
	relationsPrefix = "blueprint/relations/"
	gapsPrefix      = "blueprint/gaps/"
	faqsPrefix      = "faqs/"
)

// 四条泳道固定：customer / frontstage 在可见线上，backstage / support 在可见线下。
var lanes = []string{"customer", "frontstage", "backstage", "support"}

var laneIndex = map[string]int{
	"customer":   0,
	"frontstage": 1,
	"backstage":  2,
	"support":    3,
}

var (
	stageRe = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
	slugRe  = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
	nodeRe  = regexp.MustCompile(`^[a-z][a-z0-9-]*/[a-z0-9][a-z0-9-]*$`)
)

// Service 是服务蓝图的读写服务。读接口公开（只派生对外口径），
// 维护接口（POST/PUT/DELETE）一律要 Bearer。
type Service struct {
	Store store.Store
	Auth  *identity.Client
	Now   func() time.Time
}

// New 构造服务；Now 默认 time.Now（测试可替换）。
func New(st store.Store, auth *identity.Client) *Service {
	return &Service{Store: st, Auth: auth, Now: time.Now}
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

// Routes 把所有蓝图端点挂到 mux 上。api 包只调这一个入口。
func (s *Service) Routes(mux *http.ServeMux) {
	// 读接口（公开，派生视图）。
	mux.HandleFunc("GET /blueprint", s.handleGetBlueprint)
	mux.HandleFunc("GET /blueprint/missing", s.handleGetMissing)
	mux.HandleFunc("GET /blueprint/stages/{stage}", s.handleGetStage)
	mux.HandleFunc("GET /blueprint/nodes/{node...}", s.handleGetNode)

	// 维护接口（内部，一律要 Bearer）。
	mux.HandleFunc("POST /blueprint/stages", s.requireAuth(s.handleCreateStage))
	mux.HandleFunc("PUT /blueprint/stages/{stage}", s.requireAuth(s.handleUpdateStage))
	mux.HandleFunc("POST /blueprint/stages/{stage}/move", s.requireAuth(s.handleMoveStage))

	mux.HandleFunc("POST /blueprint/nodes", s.requireAuth(s.handleCreateNode))
	mux.HandleFunc("PUT /blueprint/nodes/{node...}", s.requireAuth(s.handleUpdateNode))
	// DELETE /blueprint/nodes/{node} 与 /blueprint/nodes/{node}/link/{slug} 共用尾部
	// 多段通配：Go 的 {node...} 必须是模式末段，挂载解挂由处理函数按路径形状分发。
	mux.HandleFunc("DELETE /blueprint/nodes/{node...}", s.requireAuth(s.handleDeleteNodeOrUnlink))
	// POST /blueprint/nodes/{node}/link 同理走尾部通配分发。
	mux.HandleFunc("POST /blueprint/nodes/{node...}", s.requireAuth(s.handlePostNodeCatchall))

	mux.HandleFunc("POST /blueprint/relations", s.requireAuth(s.handleCreateRelation))
	mux.HandleFunc("DELETE /blueprint/relations/{id}", s.requireAuth(s.handleDeleteRelation))

	mux.HandleFunc("POST /blueprint/gaps", s.requireAuth(s.handleCreateGap))
	mux.HandleFunc("POST /blueprint/gaps/{id}/resolve", s.requireAuth(s.handleResolveGap))
	mux.HandleFunc("POST /blueprint/gaps/{id}/reopen", s.requireAuth(s.handleReopenGap))
}

// requireAuth 校验 Bearer：身份判定不本地化，一律回查身份云；
// 失败走 identity.WriteHTTPError 的码表（401 / 502）。
func (s *Service) requireAuth(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.Auth == nil {
			w.Header().Set("WWW-Authenticate", identity.ChallengeNoCredentials)
			httpx.WriteError(w, httpx.Nested, http.StatusUnauthorized, identity.CodeAuthorizationRequired, "未登录或凭据无效")
			return
		}
		if _, err := s.Auth.UserInfo(r.Context(), r.Header.Get("Authorization")); err != nil {
			identity.WriteHTTPError(w, err)
			return
		}
		h(w, r)
	}
}

// ---- 对象键与持久化小工具 ----

func nodeKey(node string) string   { return nodesPrefix + node + ".json" }
func relationKey(id string) string { return relationsPrefix + id + ".json" }
func gapKey(id string) string      { return gapsPrefix + id + ".json" }
func faqKey(slug string) string    { return faqsPrefix + slug + ".json" }
func emptyLanes() []string         { return append([]string(nil), lanes...) }

// listKeys 列举 prefix 下的非目录 .json 对象键。
func (s *Service) listKeys(prefix string) ([]string, error) {
	objs, err := s.Store.List(prefix)
	if err != nil {
		return nil, err
	}
	keys := make([]string, 0, len(objs))
	for _, o := range objs {
		if strings.HasSuffix(o.Key, "/") || !strings.HasSuffix(o.Key, ".json") {
			continue
		}
		keys = append(keys, o.Key)
	}
	return keys, nil
}

// loadSkeleton 读骨架；对象不存在时按空骨架起步（空阶段、四条泳道）。
func (s *Service) loadSkeleton() (Skeleton, error) {
	sk := Skeleton{Stages: []Stage{}, Lanes: emptyLanes()}
	raw, found, err := s.Store.Get(skeletonKey)
	if err != nil {
		return Skeleton{}, err
	}
	if !found {
		return sk, nil
	}
	if err := json.Unmarshal(raw, &sk); err != nil {
		return Skeleton{}, fmt.Errorf("解析 %s 失败：%w", skeletonKey, err)
	}
	if sk.Stages == nil {
		sk.Stages = []Stage{}
	}
	sk.Lanes = emptyLanes()
	sortStages(sk.Stages)
	return sk, nil
}

func (s *Service) saveSkeleton(sk Skeleton) error {
	if sk.Stages == nil {
		sk.Stages = []Stage{}
	}
	sk.Lanes = emptyLanes()
	raw, err := json.MarshalIndent(sk, "", "  ")
	if err != nil {
		return fmt.Errorf("编码骨架失败：%w", err)
	}
	return s.Store.Put(skeletonKey, raw)
}

func sortStages(stages []Stage) {
	sort.SliceStable(stages, func(i, j int) bool {
		if stages[i].Order != stages[j].Order {
			return stages[i].Order < stages[j].Order
		}
		return stages[i].Stage < stages[j].Stage
	})
}

// renumberStages 把阶段顺序压成互不重复的 1..n。
func renumberStages(stages []Stage) {
	for i := range stages {
		stages[i].Order = i + 1
	}
}

func (s *Service) getNode(node string) (Node, bool, error) {
	raw, found, err := s.Store.Get(nodeKey(node))
	if err != nil || !found {
		return Node{}, found, err
	}
	var n Node
	if err := json.Unmarshal(raw, &n); err != nil {
		return Node{}, false, fmt.Errorf("解析 %s 失败：%w", nodeKey(node), err)
	}
	if n.Node == "" {
		n.Node = node
	}
	if n.Links == nil {
		n.Links = []string{}
	}
	return n, true, nil
}

func (s *Service) putNode(n Node) error {
	if n.Links == nil {
		n.Links = []string{}
	}
	raw, err := json.MarshalIndent(n, "", "  ")
	if err != nil {
		return fmt.Errorf("编码节点失败：%w", err)
	}
	return s.Store.Put(nodeKey(n.Node), raw)
}

func (s *Service) loadNodes() ([]Node, error) {
	keys, err := s.listKeys(nodesPrefix)
	if err != nil {
		return nil, err
	}
	nodes := make([]Node, 0, len(keys))
	for _, k := range keys {
		id := strings.TrimSuffix(strings.TrimPrefix(k, nodesPrefix), ".json")
		n, found, err := s.getNode(id)
		if err != nil {
			return nil, err
		}
		if found {
			nodes = append(nodes, n)
		}
	}
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].Node < nodes[j].Node })
	return nodes, nil
}

func (s *Service) loadRelations() ([]Relation, error) {
	keys, err := s.listKeys(relationsPrefix)
	if err != nil {
		return nil, err
	}
	rels := make([]Relation, 0, len(keys))
	for _, k := range keys {
		raw, found, err := s.Store.Get(k)
		if err != nil {
			return nil, err
		}
		if !found {
			continue
		}
		var rel Relation
		if err := json.Unmarshal(raw, &rel); err != nil {
			return nil, fmt.Errorf("解析 %s 失败：%w", k, err)
		}
		if rel.ID == "" {
			rel.ID = strings.TrimSuffix(strings.TrimPrefix(k, relationsPrefix), ".json")
		}
		rels = append(rels, rel)
	}
	sort.Slice(rels, func(i, j int) bool { return rels[i].ID < rels[j].ID })
	return rels, nil
}

func (s *Service) loadGaps() ([]Gap, error) {
	keys, err := s.listKeys(gapsPrefix)
	if err != nil {
		return nil, err
	}
	gaps := make([]Gap, 0, len(keys))
	for _, k := range keys {
		raw, found, err := s.Store.Get(k)
		if err != nil {
			return nil, err
		}
		if !found {
			continue
		}
		var g Gap
		if err := json.Unmarshal(raw, &g); err != nil {
			return nil, fmt.Errorf("解析 %s 失败：%w", k, err)
		}
		if g.ID == "" {
			g.ID = strings.TrimSuffix(strings.TrimPrefix(k, gapsPrefix), ".json")
		}
		gaps = append(gaps, g)
	}
	sort.Slice(gaps, func(i, j int) bool { return gaps[i].ID < gaps[j].ID })
	return gaps, nil
}

// nextID 用 List 现数已有对象数 +1 发号（不引额外计数器）；撞号时往后找空位。
func (s *Service) nextID(prefix, base string, keyFor func(int) string) (string, error) {
	keys, err := s.listKeys(prefix)
	if err != nil {
		return "", err
	}
	for i := len(keys) + 1; ; i++ {
		raw, found, err := s.Store.Get(keyFor(i))
		if err != nil {
			return "", err
		}
		if !found || len(raw) == 0 {
			return fmt.Sprintf("%s-%d", base, i), nil
		}
	}
}

func sortNodeViews(sk Skeleton, views []NodeView) {
	order := make(map[string]int, len(sk.Stages))
	for i, st := range sk.Stages {
		order[st.Stage] = i
	}
	sort.SliceStable(views, func(i, j int) bool {
		a, b := views[i], views[j]
		ao, aok := order[a.Stage]
		bo, bok := order[b.Stage]
		if aok != bok {
			return aok
		}
		if ao != bo {
			return ao < bo
		}
		if laneIndex[a.Lane] != laneIndex[b.Lane] {
			return laneIndex[a.Lane] < laneIndex[b.Lane]
		}
		return a.Node < b.Node
	})
}
