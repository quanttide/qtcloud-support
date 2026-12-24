# 量潮客户支持云 Studio

Flutter Web 内部工作台：问答 / 工单 / 知识库（服务蓝图）。三板块读写全部经 provider 接口（`https://api.quanttide.com/qtcloud-support`），不读本机种子；界面不做注册与令牌管理，登录走身份云 OAuth2 password（`https://api.quanttide.com/qtcloud-auth`），令牌只在内存。

## 本地运行

```bash
cd src/studio
flutter pub get
flutter run -d chrome \
  --dart-define=QTCLOUD_SUPPORT_API_BASE=https://api.quanttide.com/qtcloud-support \
  --dart-define=QTCLOUD_AUTH_BASE_URL=https://api.quanttide.com/qtcloud-auth
```

两项基址均有线上默认值，身份云缺省由 provider 基址 origin 派生 `<origin>/qtcloud-auth`。CI 构建也用同样的 `--dart-define` 注入，可通过 repo/org 变量覆盖。

## 三板块

| 导航 | 读 | 写 |
|---|---|---|
| 问答 | `GET /faqs?include=all` | `POST /faqs`（快路）、`PUT /faqs/{slug}`（修订顶替）、`POST /faqs/{slug}/promote`（慢路背书）、`publish` / `unpublish` |
| 工单 | `GET /tickets`、`GET /tickets/{no}` | `POST /tickets`（可代填）、`POST /tickets/{no}/logs`（四栏位只增不改）、`/close`（四格平权）、`/confirm`、`/decline` |
| 知识库 | `GET /blueprint`、`/blueprint/missing` | 第一版只读，不做图上编辑 |

设计纪律：不提供日志编辑入口、不并列 FAQ 历史版本、不给 `usage_count` 写口、结局与状态不用警示色；加载失败与空列表分开显示并可重试。字段口径见 `docs/api-references/provider.md`。

## 门禁与发布

`dart format --set-exit-if-changed --output=none .`、`flutter analyze`、`flutter test` 全绿后，推 `studio/v*` tag 由 `.github/workflows/deploy-studio.yml` 构建并上线到 `https://studio.support.cloud.quanttide.com`（整站 `no-cache`）。
