# TODO 1：多阶段构建。方向：
# 第一阶段：用 golang:1.25-alpine 镜像，工作目录 /src
#   先拷 go.mod go.sum 下依赖（为什么先拷这两个？想想分层缓存）
#   再拷全部源码，静态编译出二进制 server（CGO_ENABLED=0，-ldflags="-s -w"）
# 第二阶段：用 alpine:3.20，只拷二进制进来
#   装 tzdata 并设 TZ=Asia/Shanghai（为什么？保单日期用 time.Now()）
#   EXPOSE 8080，CMD 跑 ./server
# 注意：config.yaml 有真密码，绝不能拷进镜像（.dockerignore 已排除）
FROM golang:1.25-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o server .
FROM alpine:3.20
WORKDIR /app
RUN apk add --no-cache tzdata
ENV TZ=Asia/Shanghai
COPY --from=builder /src/server ./server
EXPOSE 8080
CMD ["./server"]

