# qtcloud-support-provider

量潮客户支持云的数据面服务端：Go 单二进制 + FC 3.0 容器部署。当前版本 `0.1.0-beta.1`：

- 三个板块的数据面全部可用：工单与工作日志 `/tickets*`、问答档案 `/faqs*`、服务蓝图 `/blueprint*`；
- 响应与错误体走 `quanttide-core-toolkit` 的 `httpx`（`{"error":{"code","message"}}`），写面身份回查走 `quanttide-auth-toolkit` 的 `identity`（Bearer，服务端不本地验签、不缓存）；
- 对象键布局见仓库 `CONTRIBUTING.md`，接口口径见 `docs/api-references/provider.md`。

Go 模块 `github.com/quanttide/qtcloud-support-provider`，二进制 `qtcloud-support-provider`。

## 资源与路由

路径直挂根路径，不带 `/api/v1` 一类前缀，直接以资源开头；读写口径与字段正本在 `docs/api-references/provider.md`。

| 方法 | 路径 | 用途 | 成功状态码 |
|---|---|---|---|
| GET | `/healthz` | 存活检查（公开、不校验身份），响应体 `ok\n` | 200 |
| GET | `/version` | 版本号 `{"version":"..."}`，与 `internal/version` 一致 | 200 |
| GET | `/me` | 当前登录人账号信息（`Authorization: Bearer <token>` 原样透传身份云 `/userinfo`） | 200 |
| POST | `/tickets` | 提交工单（`title` / `customer` / 可选 `submitted_by` 代填） | 201 |
| GET | `/tickets` | 工单清单（需 Bearer，`?status=` / `?outcome=` / `?limit=`） | 200 |
| GET | `/tickets/{no}` | 单张工单 + 工作日志 | 200 |
| POST | `/tickets/{no}/logs` | 追加工作日志（四栏位，只增不改） | 201 |
| POST | `/tickets/{no}/close` | 收格（四格结局之一） | 200 |
| POST | `/tickets/{no}/confirm`／`/decline` | 客户两个动作：确认／不用了 | 200 |
| GET | `/faqs` | 问答列举（对外只出在位且已上架；带 Bearer `?include=all` 看全量） | 200 |
| GET | `/faqs/{slug}` | 单条在位问答 | 200 |
| POST | `/faqs` | 快路入档（`confidence=未确认`、`published=false`） | 201 |
| PUT | `/faqs/{slug}` | 修订顶替，旧版落 `faqs/<slug>.retired/<序号>.json` | 200 |
| POST | `/faqs/{slug}/promote` | 慢路：带工单日志来源转 `已确认` | 200 |
| POST | `/faqs/{slug}/publish`／`/unpublish` | 上架／撤下 | 200 |
| GET | `/blueprint` | 派生蓝图（`?stage=` / `?lane=` / `?view=journey\|service`） | 200 |
| GET | `/blueprint/missing` | 缺口清单（`?lane=knowledge\|process` 或四条泳道之一） | 200 |
| GET | `/blueprint/stages/{stage}` | 单阶段切片 | 200 |
| GET | `/blueprint/nodes/{node}` | 单节点（坐标、挂载 FAQ、关联工单与缺口） | 200 |
| POST/PUT/DELETE | `/blueprint/stages*`、`/blueprint/nodes*`、`/blueprint/relations*`、`/blueprint/gaps*` | 蓝图维护接口组（阶段、节点、关系、问答挂载、缺口，需 Bearer） | 200/201/204 |

`/me` 与写面的身份判定不本地化、不自签 JWT、不本地验签、不缓存：无令牌 401 `authorization_required`（带 `WWW-Authenticate` 挑战头）；上游 401 按 `quanttide-auth-toolkit` 的 `identity` 码表映射（`token_revoked` / `token_expired` / `authorization_required`）；上游 500、200 但 `sub` 为空、上游连接失败一律 502 `auth_upstream_unavailable`，绝不放行。

错误统一形状：`{"error":{"code","message"}}`，成功统一 `WriteJSON`；日志用 `log/slog`（`text` / `json` 与级别可配）；进程收 SIGINT/SIGTERM 后 10 秒优雅关闭。

## 目录结构

```
src/provider/
├── Dockerfile                    # 多阶段构建：golang:1.26-alpine → alpine:3.20，非 root
├── .gitignore
├── go.mod / go.sum
├── README.md / CHANGELOG.md / AGENTS.md / CONTRIBUTING.md
├── cmd/server/main.go            # 装配、身份客户端（15s 超时）、信号监听优雅关闭
└── internal/
    ├── api/                      # 路由、/healthz、/version、/me 身份转发、统一响应
    ├── config/                   # 三段式配置与校验、AuthBase 派生
    ├── store/                    # 持久化：file / oss 两驱动（Get/Put/Delete/List）
    ├── tickets/                  # 板块一：工单、工作日志、收格与客户确认/不用了
    ├── faqs/                     # 板块二：问答快路入档、修订退位、慢路 promote、上架
    ├── blueprint/                # 板块三：阶段/节点/关系/缺口维护与派生读口
    └── version/                  # 版本号（与 CHANGELOG、tag 一致）
```

## 启动

本地（file 驱动，默认值即可）：

```bash
cd src/provider
GOPROXY=https://goproxy.cn,direct GOPRIVATE=github.com/quanttide/* go run ./cmd/server
```

容器（生产走 oss 驱动，环境变量注入）：

```bash
docker build -t qtcloud-support-provider src/provider
docker run -p 8080:8080 \
  -e QTCLOUD_SUPPORT_STORE_DRIVER=oss \
  -e QTCLOUD_SUPPORT_STORE_PATH=qtcloud-support-provider \
  -e QTCLOUD_OSS_ENDPOINT=<域名> \
  -e QTCLOUD_OSS_ACCESS_KEY_ID=<密钥ID> \
  -e QTCLOUD_OSS_ACCESS_KEY_SECRET=<密钥> \
  qtcloud-support-provider
```

### 环境变量

配置三段式：默认值 → `CONFIG_PATH` 指向的 JSON → 环境变量逐项覆盖；任何一段不合法直接启动失败，不带病跑。环境变量前缀统一 `QTCLOUD_SUPPORT_`；OSS 凭证沿用组织统一前缀 `QTCLOUD_OSS_`（同样可用 `QTCLOUD_SUPPORT_OSS_*` 覆盖）。

| 变量 | 默认值 | 说明 |
|---|---|---|
| `CONFIG_PATH` | — | JSON 配置文件路径 |
| `QTCLOUD_SUPPORT_PORT` | `8080` | 监听端口（1-65535） |
| `QTCLOUD_SUPPORT_API_BASE_URL` | `https://api.quanttide.com` | API 网关基址；身份云由它派生成 `<base>/qtcloud-auth` |
| `QTCLOUD_SUPPORT_STORE_DRIVER` | `file` | 存储驱动：`file` / `oss` |
| `QTCLOUD_SUPPORT_STORE_PATH` | `data` | file：本地目录；oss：桶名 |
| `QTCLOUD_SUPPORT_STORE_KEY` | `support.json` | file：目录下的文件名；oss：对象键 |
| `QTCLOUD_SUPPORT_LOG_LEVEL` | `info` | 日志级别：`debug` / `info` / `warn` / `error` |
| `QTCLOUD_SUPPORT_LOG_FORMAT` | `text` | 日志格式：`text` / `json` |
| `QTCLOUD_OSS_ENDPOINT` / `QTCLOUD_SUPPORT_OSS_ENDPOINT` | `oss-cn-hangzhou.aliyuncs.com` | OSS 接入点 |
| `QTCLOUD_OSS_ACCESS_KEY_ID` / `QTCLOUD_SUPPORT_OSS_ACCESS_KEY_ID` | — | OSS 密钥 ID（oss 驱动必填） |
| `QTCLOUD_OSS_ACCESS_KEY_SECRET` / `QTCLOUD_SUPPORT_OSS_ACCESS_KEY_SECRET` | — | OSS 密钥（oss 驱动必填） |

密钥只经环境变量注入，不写进仓库、不进镜像层。oss 驱动缺桶名或凭证时启动失败，不静默降级到 file；读失败一律返回 error，不伪装成空。

## 验证命令

```bash
cd src/provider
gofmt -l .                                    # 必须为空
GOPROXY=https://goproxy.cn,direct GOPRIVATE=github.com/quanttide/* go build ./...
GOPROXY=https://goproxy.cn,direct GOPRIVATE=github.com/quanttide/* go vet ./...
GOPROXY=https://goproxy.cn,direct GOPRIVATE=github.com/quanttide/* go test ./... -count=1

# 起服务后打接口
QTCLOUD_SUPPORT_PORT=8099 go run ./cmd/server &
curl -s -i localhost:8099/healthz   # 200 ok
curl -s -i localhost:8099/version   # 200 {"version":"0.1.0-beta.1"}
curl -s -i localhost:8099/me        # 401 authorization_required + WWW-Authenticate
curl -s -i localhost:8099/faqs      # 200 []
```
