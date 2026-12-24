# TODO — 0.1.0 线的预发布晋级

这条线的正式版目标是把**三个板块**做出来：① 常规工单系统（提交 → 回答 → 状态流转）② 总结问答（原料蒸成问答，可上架）③ 服务蓝图（把问答按客户阶段与可见线上下串成施工图，缺口挂能力）。各端位的内容见 `src/<端位>/ROADMAP.md`。

版本序列按四段走：`0.1.0-alpha.N` → `0.1.0-beta.1` → `0.1.0-rc.1` → `0.1.0` 正式版。每段判据达到了才升下一段；同段内没有破坏性变更一律走 patch（`alpha.N` 递增），不跳号、不升 minor。

**起点**：`provider/v0.1.0-alpha.1`、`cli/v0.1.0-alpha.1` 与 `studio/v0.1.0-alpha.1` 已发（骨架与身份回查；studio 首次上线，仍是本机种子）；`site/v0.1.0`、`lite/v0.1.0` 的 tag 已用在骨架首发上（内嵌种子数据），本线正式版内容对这两端是**下一版**——同号发布时按下一可用号走（现议 `v0.1.1`），号由用户定。

## alpha 段（进行中）

各端位把三板块收进 alpha，主线是 provider 的数据面：

- [x] provider：工单写面与读面（`POST /tickets`、`GET /tickets`、`GET /tickets/{no}`）、日志追加（只增不改）、状态流转与四格结局（`/close`、`/confirm`）
- [x] provider：问答面（`POST /faqs` 快路、`/faqs/{slug}/promote` 慢路、`PUT /faqs/{slug}` 顶替、`POST /faqs/{slug}/publish` 上架）
- [x] provider：服务蓝图面（`GET /blueprint`、`/blueprint/missing`、`/blueprint/stages/{stage}`、`/blueprint/nodes/{node}`，加阶段/节点/关系/挂载/缺口的维护接口）
- [ ] cli：三个板块的命令（`ticket …`、`faqs …`、`blueprint …`），与 provider 同名同形字段
- [ ] lite：删内嵌种子改读接口，加问答与全景图只读视图，三态齐
- [ ] site：首屏与三节按三板块重写，「对外怎么接入」一节说明不做门户
- [x] studio（`studio/v0.1.0-alpha.2`）：删本机种子接 provider 接口，独立登录走身份云，工单屏可提交/应答/收格，问答屏可快路入档/慢路背书/上架，蓝图屏只读

**升 beta 的判据**：三个板块在 provider 上接口齐、经 `https://api.quanttide.com/qtcloud-support` 实测通，网关登记表与实现同批；文档里不再有把「草案」当现值引用的接口；本地 `file` 驱动跑通一条链（提交 → 应答 → 落日志 → 收格 → 出问答 → 上架 → 蓝图读到）。

## beta 段

- [ ] 端到端真跑一遍（本地 `file` 驱动 + 线上真桶各一次）：工单闭环、快路去重、慢路提炼、上架后退位、蓝图缺口
- [x] studio 首次上线（`studio/v0.1.0-alpha.1`）：web 平台文件、站点桶、`deploy-studio.yml`（整站 no-cache、根路径改写只做 `^/$`）
- [ ] lite 线上真浏览器验过（390px 与桌面各一遍），错误态不是空列表
- [ ] 网关登记（`/tickets*`、`/faqs*`、`/blueprint*`）写进范畴仓登记表并跑完；写方法的触发器 `methods` 已放开
- [ ] 证书、CI 前置写进 `manifests/terraform/README.md` 与各端位 README

**升 rc 的判据**：beta 段五项完成；接口形状冻结（路径、字段、错误码此后只许缺陷修复与文档改动）。

## rc 段

- [ ] 只改缺陷与文档；接口路径、字段、错误码全部冻结（从 `provider/v0.1.0-rc.1`、`cli/v0.1.0-rc.1` 起宣布冻结）
- [ ] 各端位 CHANGELOG 收口到 `0.1.0-rc.1`，版本号与 tag 三处同号
- [ ] 平台仓应用表的版本列同步
- [ ] 观察期无阻塞缺陷

**阻塞缺陷的口径（任一即阻塞，出现就修，修完重新起算）**：

1. 端位线上不可用——站点或 lite 打不开、网关或函数 5xx。
2. `/version` 与 tag 不同号，或 crates.io 上的版本与本仓 tag 不一致。
3. 写口鉴权漏——无令牌或无身份云令牌也能写入；或写成功但读回对不上。
4. 文档把「没做」写成「已做」——写在 0.1.0 范围里的能力有「草案 / 未实现」字样。
5. **日志被改**——日志接口出现 UPDATE/DELETE，或界面上出现「编辑日志」入口。

**观察期**：从 `0.1.0-rc.1` 上线起满七天，期间阻塞缺陷为零，并真跑一遍自举（提一张工单 → 应答收格 → 提炼出一条问答 → 上架 → 蓝图读到）。两条都满足即可置 `0.1.0`。

**升正式版的判据**：观察期满足；文档无「草案 / 未实现」挂在 0.1.0 范围的能力上。

## 正式版 `0.1.0`

- [ ] 各端位正式 tag：`provider/v0.1.0`、`cli/v0.1.0`、`studio/v0.1.0`；`site` 与 `lite` 的正式内容按下一可用号打（现议 `v0.1.1`）
- [ ] 线上回读三处：`/version` 与 tag 同号、站点与 lite 均 200、网关端点通；crates.io `qtcloud-support-cli 0.1.0`
- [ ] 平台仓应用表、仓根 CHANGELOG 的 `[Unreleased]` 收口

## 待定（需要拍板）

- `site` / `lite` 的正式版号：`v0.1.1` 还是另开 `0.2.0`
- studio 的构建产物上线：排 beta 段（本计划）还是推到正式版之后
- `qtsupport` 下线后的对外口径是否要在 `data/brochure` 另写一版
