# qtcloud-support-lite

量潮客户支持云的**内部轻端**——把工作台压成一张清单：工单、日志四栏位（问了什么 / 答了什么 / 依据 / 结局）、四格结局。

轻端，与 `src/studio`（完整工作台）同属这一侧；对外不另立门户（原 `qtsupport` 已下线归档），外部经 provider 接口接入。

## 开发

```bash
npm install
npm test        # vitest
npm run lint    # eslint
npm run build   # tsc -b && vite build
```

## 发布

`lite/*` tag → `.github/workflows/deploy-lite.yml` → Terraform（桶 / CDN / DNS）→ 构建 → 上传 OSS → 刷 CDN。

- 线上：<https://lite.support.cloud.quanttide.com>
- 桶：`qtcloud-support-lite`；IaC 见 `manifests/terraform/lite.tf`
- 证书：四层子域，`*.quanttide.com` 泛域名不覆盖，须 acme.sh 单域名证书

## 数据

`src/data/tickets.ts` 是 `data/journal` 案例快照的脱敏投影：客户只留代号，答复只留要点，联系渠道不写。完整日志在 journal 仓，本站不复制原文。
