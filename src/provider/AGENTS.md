# Agent Instructions

## 这个端位是什么

qtcloud-support 的服务端端位（provider）：Go 单二进制、容器部署到阿里云 FC 3.0，经标准 API 网关暴露为 `https://api.quanttide.com/qtcloud-support`。它只做资源存取与身份回查，不做业务判断。

本版只有服务骨架与身份回查（`/healthz`、`/version`、`/me`）：数据桶 `qtcloud-support-provider` 已按约定建好并为下一版的业务面对象预留，这一版不往里写对象。

## 关键文件

| 文件 | 用途 |
|---|---|
| `CONTRIBUTING.md` | 数据纪律与提交前必读（必须用 OSS、禁止 `tmp/`、不引别的仓当事实源） |
| `internal/config/config.go` | 环境变量表（`QTCLOUD_SUPPORT_*`，OSS 凭证用组织统一前缀 `QTCLOUD_OSS_*`） |
| `internal/store/` | `file` 与 `oss` 两个驱动；`Config.Path` 语义随驱动变，对象键单独 `Key` |
| `internal/api/router.go` | 路由表：`/healthz`、`/version`、`/me`（路径直挂资源，禁 `/api/v1` 前缀） |
| `internal/version/version.go` | 版本号，与 CHANGELOG 小节、tag 三者一致 |
| `../manifests/terraform/{oss,fc}.tf` | 数据桶与 FC 函数（状态键 `qtcloud-support/provider.tfstate`） |
| `../../.github/workflows/deploy-provider.yml` | tag 触发的发版流水线（质量门禁 → 推镜像 → terraform apply → 回读） |

## 工作纪律

- 改完跑：`gofmt -l .`（应无输出）、`go build ./... && go vet ./... && go test ./... -count=1`；拉依赖用 `GOPROXY=https://goproxy.cn,direct GOPRIVATE=github.com/quanttide/*`。
- 凭证只经环境变量注入，绝不写进代码或仓库；缺凭证时进程必须启动失败，不静默降级到 `file`。
- 发版打 `provider/v<版本>` tag；打 tag 前 `version.go`、`CHANGELOG.md` 的 `## [provider/v<版本>] - <日期>` 小节与 tag 号必须逐字一致（流水线的 version-gate 就 grep 这两处）。
- 身份回查一律走身份云（toolkit 的 `identity.WriteHTTPError` 出错误码），不本地解析或验签 JWT、不缓存。

## 提交纪律

提交与推送按应用仓 `CONTRIBUTING.md` 与仓族三层流程（端位仓 → 域仓指针 → 根仓指针）走；提交信息写清改了什么与所涉版本号。
