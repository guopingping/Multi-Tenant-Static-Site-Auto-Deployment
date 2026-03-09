FROM docker.m.daocloud.io/library/golang:1.25-alpine AS builder
ENV GOPROXY=https://goproxy.cn,direct
ENV GONOSUMDB=*
WORKDIR /app
COPY go.mod ./
RUN go mod download || true
COPY . .
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -o server .

FROM docker.m.daocloud.io/library/alpine:latest
WORKDIR /app
COPY --from=builder /app/server /app/server
CMD ["/app/server"]
