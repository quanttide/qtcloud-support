# qtcloud-support-site

量潮客户支持云的**对外展示站**——讲清一件事：这里的一等实体是「问题 → 解决方案」，一轮服务结束留下的是能再被取用的解决方案，不是一单归档。

工作台是 `src/studio`；本站只做介绍，不承载任何客户数据。原 `qtsupport` 门户已下线归档，对外取用改走 provider 接口。

## 开发

```bash
npm install
npm test        # vitest
npm run lint    # eslint
npm run build   # tsc -b && vite build
```

## 发布

`site/*` tag → `.github/workflows/deploy-site.yml` → Terraform（桶 / CDN / DNS）→ 构建 → 上传 OSS → 刷 CDN。

- 线上：<https://support.cloud.quanttide.com>
- 桶：`qtcloud-support-site`；IaC 见 `manifests/terraform/site.tf`
- 证书：三层子域，`*.quanttide.com` 泛域名不覆盖，须 acme.sh 单域名证书

## 文案

全部文案在 `src/data/sections.ts`，口径与领域仓 `domains/quanttide-support/AGENTS.md` 一致；改说法先改档案认知，再改本文件，不在页面上临时造词。
