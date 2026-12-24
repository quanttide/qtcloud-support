# 量潮客户支持云文档

qtcloud-support 的文档源文件，用 MyST Markdown 写，发布到 [docs.support.cloud.quanttide.com](https://docs.support.cloud.quanttide.com)。

核心循环：工单 → 工作日志 → 客户确认（记录段），确认过的日志 → 解决方案（加工整理段）。本云只有一个提交面与数据面，外部系统与内部支持人员共用 provider 接口，CLI 是同一套接口的命令行入口。

## 目录

- `README.md` — 站点首页与入口导航。
- `myst.yml` — 站点标题、描述与目录配置。
- `user-guide/` — 使用方式与核心循环。
- `dev-guide/` — 设计原则、接口与展现面、工程纪律。
- `api-references/` — provider 接口参考与 CLI 参考。

## 内容

- [用户指南](user-guide/index.md) — 客户支持云是什么、核心循环、积累了什么资产、怎么衡量。
- [开发指南](dev-guide/index.md) — 设计原则、接口与展现面、设计纪律、资产模型与数据形状。
- [Provider API 参考](api-references/provider.md) — 唯一数据面与提交面的端点、字段、错误码，含 FAQ 领域模型与服务蓝图。
- [CLI 参考](api-references/cli.md) — `qtcloud-support` 的骨架命令、共享凭据口径与三板块命令面。

## 本地预览

需要 Node.js 与 MyST：

```bash
npm install -g mystmd
cd docs
myst start
```

构建静态页用 `myst build --html`，产物在 `docs/_build/html`。

## 发布

推 `docs/v<版本>` 标签触发 `deploy-docs.yml`：构建 MyST HTML → terraform 只 apply docs 资源（桶、CDN、DNS）→ 上传 OSS → 刷新 CDN。
