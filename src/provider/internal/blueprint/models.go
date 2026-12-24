// Package blueprint 实现服务蓝图（/blueprint）的数据面：阶段、泳道、节点、关系、
// 缺口与问答挂载。
//
// 读接口一律派生：骨架来自 blueprint/skeleton.json 与 blueprint/nodes、relations、
// gaps 对象；FAQ 与工单按节点挂载的 slug 在读取时实时聚合，不另落一份。
// 对外只出「在位且已上架」的 FAQ；带 Authorization 的内部视角不过滤。
//
// 对象键布局（docs/api-references/provider.md 6.4）：
//
//	blueprint/skeleton.json          # 阶段顺序 + 泳道定义
//	blueprint/nodes/<node>.json      # 节点：泳道、坐标、挂载 slug 列表
//	blueprint/relations/<id>.json    # 边：类型（hierarchy / sequence）+ 两端
//	blueprint/gaps/<id>.json         # 缺口：落点泳道、状态、关联节点
//
// 节点 id 形如 use/voucher，对象键即 blueprint/nodes/use/voucher.json。
package blueprint

import (
	"time"
)

// Stage 是蓝图横轴的一个客户阶段。
type Stage struct {
	Stage string `json:"stage"`
	Title string `json:"title"`
	Order int    `json:"order"`
}

// Skeleton 是 blueprint/skeleton.json 的形状：阶段数组 + 四条泳道定义。
type Skeleton struct {
	Stages []Stage  `json:"stages"`
	Lanes  []string `json:"lanes"`
}

// Node 是 blueprint/nodes/<node>.json 的形状：坐标 + 挂载的 FAQ slug 列表。
type Node struct {
	Node  string   `json:"node"`
	Stage string   `json:"stage"`
	Lane  string   `json:"lane"`
	Links []string `json:"links"`
}

// Relation 是两个蓝图对象之间的一条边：层级边（hierarchy）或时序边（sequence）。
type Relation struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	From string `json:"from"`
	To   string `json:"to"`
}

// 关系类型枚举。
const (
	RelationHierarchy = "hierarchy"
	RelationSequence  = "sequence"
)

// Gap 是一个能力缺口：落后台与支撑泳道，可闭环（open / resolved）。
type Gap struct {
	ID        string    `json:"id"`
	Node      string    `json:"node"`
	Lane      string    `json:"lane"`
	Kind      string    `json:"kind"`
	Question  string    `json:"question"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// 缺口类型与状态枚举。
const (
	GapKindKnowledge = "知识"
	GapKindProcess   = "流程"
	GapKindPeople    = "人"

	GapStatusOpen     = "open"
	GapStatusResolved = "resolved"
)

// FAQ 领域对象的读取子集（faqs/<slug>.json）；蓝图只聚合读，不写 FAQ。
type faqSource struct {
	Type string `json:"type"`
	Ref  string `json:"ref"`
	At   string `json:"at"`
}

type faqObject struct {
	Slug       string      `json:"slug"`
	Question   string      `json:"question"`
	Confidence string      `json:"confidence"`
	Status     string      `json:"status"`
	Published  *bool       `json:"published"`
	UsageCount int         `json:"usage_count"`
	Sources    []faqSource `json:"sources"`
}

// FAQBrief 是蓝图读面聚合出的一条 FAQ 摘要。
type FAQBrief struct {
	Slug       string `json:"slug"`
	Question   string `json:"question"`
	Confidence string `json:"confidence"`
	UsageCount int    `json:"usage_count"`
}

// GapBrief 是节点视图里挂着的缺口摘要。
type GapBrief struct {
	ID     string `json:"id"`
	Kind   string `json:"kind"`
	Status string `json:"status"`
}

// NodeView 是节点的派生视图（6.5）：骨架坐标 + 聚合 FAQ / 工单 / 未闭环缺口。
type NodeView struct {
	Node    string     `json:"node"`
	Stage   string     `json:"stage"`
	Lane    string     `json:"lane"`
	Links   []string   `json:"links"`
	FAQs    []FAQBrief `json:"faqs"`
	Tickets []string   `json:"tickets"`
	Gaps    []GapBrief `json:"gaps"`
}

// BlueprintView 是 GET /blueprint 的响应。
type BlueprintView struct {
	View      string     `json:"view"`
	Stages    []Stage    `json:"stages"`
	Lanes     []string   `json:"lanes"`
	Nodes     []NodeView `json:"nodes"`
	Relations []Relation `json:"relations"`
	Gaps      []Gap      `json:"gaps"`
}

// MissingView 是 GET /blueprint/missing 的响应。
type MissingView struct {
	Lane string `json:"lane,omitempty"`
	Gaps []Gap  `json:"gaps"`
}

// StageSlice 是 GET /blueprint/stages/{stage} 的响应：四泳道 + 挂载 FAQ + 关联工单量。
type StageSlice struct {
	Stage       Stage                 `json:"stage"`
	Lanes       []string              `json:"lanes"`
	ByLane      map[string][]NodeView `json:"by_lane"`
	Nodes       []NodeView            `json:"nodes"`
	FAQs        []FAQBrief            `json:"faqs"`
	Tickets     []string              `json:"tickets"`
	TicketCount int                   `json:"ticket_count"`
}
