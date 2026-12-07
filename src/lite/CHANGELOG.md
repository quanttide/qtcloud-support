# CHANGELOG

## [0.1.0] - 2026-12-07

### Added

- 内部轻端首版：工单清单 + 日志四栏位（问了什么 / 答了什么 / 依据 / 结局）+ 四格结局（已确认 / 超时 / 客户不回 / 转出），结局徽标同一样式，不把后三格做成警示色
- 种子数据取 `data/journal` 案例快照的脱敏投影（客户代号、答复要点、不含联系渠道）
- 部署链路：`lite/*` tag → `.github/workflows/deploy-lite.yml`（Terraform 建桶 / CDN / DNS → npm ci + vite build → 上传 OSS → 刷 CDN），域名 `lite.support.cloud.quanttide.com`
- 骨架照同域 `apps/qtsupport/src/lite`；`npm test` 3 例、`npm run lint`、`npm run build` 通过
