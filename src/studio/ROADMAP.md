# ROADMAP — qtcloud-support studio

当前版本 `0.1.0-alpha.2+1`（pubspec，对应 `studio/v0.1.0-alpha.2`）：三板块已接 provider 数据面，删本机种子与自动应答原型；已上线到 `studio.support.cloud.quanttide.com`（整站 no-cache、根路径改写只做 `^/$`）。

studio 是**写面的界面**：三个板块的日常操作在这里发生；接口一方在 provider，数据只走接口；身份由身份云校验，登录页只换令牌、不自建用户体系。

## 本版：`0.1.0` 正式版（三板块工作面 + 首次上线）

- [x] 接 provider 接口：删本机种子（`assets/data`、`seed_loader.dart`、`matcher.dart`），全部数据经网关读（基址走构建期 `--dart-define`，默认 `https://api.quanttide.com/qtcloud-support`）；登录独立走身份云 OAuth2 password（`--dart-define=QTCLOUD_AUTH_BASE_URL`，默认按网关 origin 派生），令牌只在内存，界面不做注册与令牌管理
- [x] 工单屏：提工单（可代外部提交，代填记提交人）、应答落日志（四栏位）、选四格结局、送客户确认（确认 / 不用了）；**界面上不存在「编辑日志」入口**（缺按钮比灰按钮好）
- [x] 问答屏：快路入档、编辑适用条件、上架 / 撤下、修订、慢路背书（带工单日志来源）；修订即顶替，界面不并列两版、不给「挑历史版本」入口
- [x] 服务蓝图屏：读 `/blueprint` 与 `/blueprint/missing` 展示阶段 × 四泳道、挂载问答与缺口；第一版只读，不做图上编辑
- [x] 结局与状态不要警示色：四格同样式同权重
- [x] 首次上线（`studio/v0.1.0-alpha.1`）：web 平台文件就位、`flutter build web --release --dart-define=<基址>`、站点桶与 `deploy-studio.yml`（CDN 整站 no-cache，根路径改写只做 `^/$`）
- [x] `dart format`、`flutter analyze` 与 `flutter test` 全绿（CI 的 flutter 版本钉死 3.44.9）

## 待定

- 三板块之外要不要一个「取用计数」概览页（数由接口埋点给，界面只能读）
- studio 上线排在正式版之前还是之后（先上线再加蓝图屏，或反之）——首次上线已按 alpha 提前落地

## 不做的事

- 不做自建用户体系、注册、找回密码（登录页走身份云 OAuth2 password；令牌只在内存）
- 不做面向客户的界面（外部系统接接口，不做门户）
- 不做日志编辑、删工单、跨客户看日志的入口（语义上不允许的动作不做出来）
- 不做离线模式与本地数据库

## 验收判据

- 三板块各一条链在 studio 上点得完，落盘结果经 `cli`/接口读回一致
- 界面上搜不到「编辑日志」「修改结局」一类入口
- 上线后线上 200，且 `main.dart.js` 不被长缓存（发版后换壳见效）
