# 量潮客户支持云（qtcloud-support）

量潮客户支持领域的内部工作台——库存。用户是内部支持人员：工单、工作日志、解决方案在这里生产与存放，不上架给客户看。

## 结构

```
src/studio/       # 内部工作台（Flutter Web：问答 / 工单 / 知识库）
src/site/         # 对外展示站（React + Vite：讲清「问题 → 解决方案」）
src/lite/         # 内部轻端（React + Vite：工单清单 + 日志四栏位）
docs/user-guide/  # 使用方式
docs/dev-guide/   # 开发原则与路线
```

## 发布

按 scope 打 tag 触发对应流水线，构建 → OSS 桶 → CDN：

| tag | 工作流 | 桶 / CDN |
|---|---|---|
| `site/*` | `deploy-site.yml` | `qtcloud-support-site` / `support.cloud.quanttide.com` |
| `lite/*` | `deploy-lite.yml` | `qtcloud-support-lite` / `lite.support.cloud.quanttide.com` |

版本号由用户定；IaC 见 `manifests/terraform/`。

## 关联仓库

- [qtsupport](https://github.com/quanttide/qtsupport)：对外门户——货架（support.quanttide.com）。库存里经客户确认的解决方案上架到这里；独立仓库。
