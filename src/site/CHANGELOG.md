# CHANGELOG

## [0.1.0] - 2026-12-07

### Added

- 对外展示站首版：定位（一等实体是问题 → 解决方案）、服务循环四段（工单 / 工作日志 / 客户确认 / 解决方案）、留下的资产、两端分工（库存 / 货架）、两条判据（回溯查得到确认过的日志、解决方案被取用次数）
- 文案集中在 `src/data/sections.ts`，口径与领域仓 `AGENTS.md` 一致；不含客户数据
- 部署链路：`site/*` tag → `.github/workflows/deploy-site.yml`（Terraform 建桶 / CDN / DNS → npm ci + vite build → 上传 OSS → 刷 CDN），域名 `support.cloud.quanttide.com`
- 骨架照同域 `apps/qtsupport/src/site`；`npm test` 3 例、`npm run lint`、`npm run build` 通过
