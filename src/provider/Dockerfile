# 构建阶段：只产出一个静态二进制
FROM golang:1.26-alpine AS build

# go.mod 有非标准库依赖（aliyun-oss-go-sdk）：GOPROXY 走国内代理，
# GOPRIVATE 兜住 quanttide 私有模块，git 给 direct 兜底用。
ENV GOPROXY=https://goproxy.cn,direct \
    GOPRIVATE=github.com/quanttide/* \
    CGO_ENABLED=0

RUN apk add --no-cache git

WORKDIR /src

# 先只拷依赖清单，层缓存住 go mod download
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -trimpath -ldflags="-s -w" \
    -o /out/qtcloud-support-provider ./cmd/server

# 运行阶段：alpine 3.20，非 root
FROM alpine:3.20

# ca-certificates：本服务要出网访问身份云（https），alpine 基础镜像不自带根证书
RUN apk add --no-cache ca-certificates \
    && addgroup -S app \
    && adduser -S -G app -h /home/app app

COPY --from=build /out/qtcloud-support-provider /usr/local/bin/qtcloud-support-provider

# store 默认路径是相对 cwd 的 "data"：cwd 定在 /home/app 并预建可写目录，
# 否则非 root 用户建目录会 permission denied，实例起来即退出。
WORKDIR /home/app
RUN mkdir -p /home/app/data && chown -R app:app /home/app

USER app

EXPOSE 8080

ENTRYPOINT ["qtcloud-support-provider"]
