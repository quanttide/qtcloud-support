# CONTRIBUTING

## 提交规则

每次 commit 以后自动 push。

## 对象键布局（provider 数据桶 `qtcloud-support-provider`，私有）

数据面只有对象存储这一套基座，键即约定；改布局要连 `src/provider/internal/config` 的键前缀与文档一起改。

```text
tickets/<年-月>/<no>.json             # 工单
tickets/<年-月>/<no>/logs/<序号>.json   # 工作日志（只增不改，更正用 corrects 指向被更正那条）
faqs/<slug>.json                      # FAQ 在位版本（快照式，只有一份在位）
faqs/<slug>.retired/<序号>.json         # 退位旧版（不给读口，只在修订时落下）
blueprint/skeleton.json               # 蓝图骨架：阶段顺序 + 四条泳道定义
blueprint/nodes/<node>.json           # 蓝图节点：泳道、坐标、挂载的 slug 列表
blueprint/relations/<id>.json         # 蓝图边：hierarchy（层级）/ sequence（时序）+ 两端
blueprint/gaps/<id>.json                # 缺口：落点泳道、kind（知识/流程/人）、状态、关联节点
```

- 口径与字段正本在 `docs/api-references/provider.md`（FAQ 领域模型第 5 节、服务蓝图第 6 节）；
- FAQ 与工单在蓝图里是**读时聚合**出来的，不另落一份副本；
- 桶私有，读写在 FC 内完成，不对外直连。

## 其他约定

应用仓的开发原则见领域仓 `domains/quanttide-support/AGENTS.md`。
