# syntax=docker/dockerfile:1.7

# =============================================================================
# lighthouse — Gin + MySQL 后端
#
# 构建上下文是模块目录：
#   cd guitar/apps/lighthouse
#   docker build -t lighthouse:latest .
#
# 运行（数据库在宿主机时）：
#   docker run --rm -p 55556:55556 \
#     -e DB_ADDR=host.docker.internal:3306 \
#     lighthouse:latest
#
# 运行（compose 里 MySQL 服务名为 mysql）：
#   docker run --rm -p 55556:55556 -e DB_ADDR=mysql:3306 lighthouse:latest
# =============================================================================

ARG GO_VERSION=1.27.3
ARG GOPROXY=https://goproxy.cn,direct

# -----------------------------------------------------------------------------
# 1) 构建阶段
# -----------------------------------------------------------------------------
FROM golang:${GO_VERSION}-bookworm AS build

ARG GOPROXY
ENV GOPROXY=${GOPROXY}

WORKDIR /src

# 先拷依赖清单，go mod download 这一层可以缓存
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY . .

# 静态编译，运行阶段不需要 libc
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/lighthouse ./cmd

# -----------------------------------------------------------------------------
# 2) 运行阶段
# -----------------------------------------------------------------------------
FROM alpine:3.22 AS runtime

# ca-certificates：将来接 HTTPS 外部服务时用；tzdata：DSN 里的 loc=Local 需要
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S app \
    && adduser -S -G app app

WORKDIR /app
COPY --from=build /out/lighthouse ./lighthouse

# 容器里必须监听 0.0.0.0，否则端口映射进来也连不到
ENV HTTP_ADDR=0.0.0.0:55556 \
    DB_ADDR=host.docker.internal:3306 \
    TZ=Asia/Shanghai

USER app
EXPOSE 55556

ENTRYPOINT ["/app/lighthouse"]
