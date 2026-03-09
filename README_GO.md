# Multi-Tenant Static Site Auto Deployment

> **项目名称**：deeplumen-homework2-go
> **技术栈**：Go 1.25 · Gin · Docker SDK · Nginx · Docker Compose
> **文档生成日期**：2026-03-09

## 1. 项目概述
一个能够 **自动部署静态站点并按子域名隔离租户** 的系统,允许用户通过 RESTful API 将 ZIP 格式的静态网站部署到独立的子域名下。每个租户（tenant）获得一个形如 `{tenant}.deeplumen.me` 的专属访问地址，各租户之间完全隔离。

**核心能力：**

| 能力 | 说明 |
|------|------|
| 站点部署 | 上传 ZIP 包，自动解压并托管 |
| 子域名路由 | 每个租户独享一个子域名 |
| SPA 支持 | 支持单页应用（React/Vue/Angular 等）路由 |
| dashboard | 管理员可查看租户列表、站点列表、站点访问量等 |
| 零停机更新 | 原子替换 + Nginx 优雅重载 |
| 安全防护 | ZIP 路径穿越检测、ZIP 炸弹防护、租户名白名单 |
| 元数据持久化 | 记录首次部署时间与最后更新时间 |


## 2. 整体架构设计

```
┌─────────────────────────────────────────────────────────────┐
│                        外部请求方                            │
│                   (curl / 浏览器 / 客户端)                   │
└──────────────┬──────────────────────────┬───────────────────┘
               │ API 请求 :8000            │ 网站访问 :80
               ▼                          ▼
┌──────────────────────────┐  ┌──────────────────────────────┐
│     Go API 容器           │  │       Nginx 容器              │
│  (container: site-api)   │  │  (container: site-nginx)     │
│                          │  │                              │
│  ┌────────────────────┐  │  │  ┌──────────────────────┐   │
│  │   Gin HTTP 路由    │  │  │  │  虚拟主机配置         │   │
│  │  POST /deploy      │  │  │  │  user1.deeplumen.me → 404  │   │
│  │  GET  /sites       │  │  │  │  user1.deeplumen.me → /... │   │
│  │  DELETE /sites/:t  │  │  │  │  *.conf (动态生成)    │   │
│  │  GET  /health      │  │  │  └──────────────────────┘   │
│  └────────┬───────────┘  │  └──────────────┬───────────────┘
│           │              │                 │ 读取静态文件
│  ┌────────▼───────────┐  │                 │
│  │    业务逻辑层       │  │  ┌──────────────▼───────────────┐
│  │  handlers/         │  │  │        共享 Docker Volume     │
│  │  services/         │  │  │                              │
│  │  utils/            │  │  │  sites_data:/sites           │
│  └────────┬───────────┘  │  │  ├── user1/                 │
│           │              │  │  │   ├── index.html          │
│           │ Docker API   │  │  │   └── metadata.json       │
│           ▼              │  │  └── user2/                  │
│  ┌────────────────────┐  │  │      └── ...                │
│  │  Docker Client     │◄─┼──┤                              │
│  │  (exec nginx -t)   │  │  │  nginx_conf:/etc/nginx/...   │
│  │  (exec nginx -s    │  │  │  ├── user1.conf              │
│  │   reload)          │  │  │  └── user2.conf              │
│  └────────────────────┘  │  └──────────────────────────────┘
└──────────────────────────┘
         │
         ▼ /var/run/docker.sock
┌──────────────────────────┐
│      Docker Daemon        │
└──────────────────────────┘
```

**架构要点：**

1. **双容器架构**：API 容器负责业务逻辑，Nginx 容器负责流量路由，两者通过共享 Volume 共享数据
2. **Docker Socket 通信**：API 容器通过挂载 `/var/run/docker.sock` 获得直接调用 Docker API 的能力，从而向 Nginx 容器内发送 `nginx -t` 和 `nginx -s reload` 命令
3. **共享卷**：
   - `sites_data`：存放解压后的静态文件（API 容器可读写，Nginx 容器只读）
   - `nginx_conf`：存放动态生成的每租户 Nginx 配置文件（双方可读写）
4. **subdomain 路由**：利用 `deeplumen.me` 域名（该域名将所有子域名 DNS 解析到 `127.0.0.1`），无需配置 DNS 即可在本地测试

---

## 3. 目录结构

```
deeplumen-homework2-go/
├── api/                          # Go 应用程序根目录
│   ├── main.go                   # 程序入口，路由注册
│   ├── go.mod                    # Go 模块声明与直接依赖
│   ├── go.sum                    # 所有依赖的校验和锁文件
│   ├── Dockerfile                # Go 应用多阶段构建镜像
│   ├── config/
│   │   └── config.go             # 环境变量配置加载
│   ├── models/
│   │   └── schemas.go            # 请求/响应的数据结构定义
│   ├── handlers/
│   │   └── sites.go              # HTTP 请求处理器（Controller 层）
│   ├── services/
│   │   ├── site_manager.go       # 站点文件系统管理（Service 层）
│   │   ├── nginx_manager.go      # Nginx 配置文件生成与管理
│   │   └── docker_client.go      # Docker API 封装（与 Nginx 容器通信）
│   └── utils/
│       └── validation.go         # 租户名 & ZIP 文件安全校验
├── nginx/
│   ├── Dockerfile                # Nginx Alpine 镜像构建
│   └── nginx.conf                # Nginx 主配置（含兜底 404 服务器）
├── scripts/
│   └── demo.sh                   # 功能演示脚本
├── sample-site/
│   └── demo.zip                  # 示例静态网站 ZIP 包
└── docker-compose.yml            # 双容器编排文件
```

## 4. API 接口文档

### POST /deploy — 部署站点

**请求：**
```
Content-Type: multipart/form-data

字段名          类型    必填   说明
tenant         string  是    租户 ID（DNS 安全，2-63字符）
site_package   file    是    ZIP 格式的静态网站包
```

**成功响应（HTTP 201 Created）：**
```json
{
    "tenant": "user1",
    "url": "http://user1.deeplumen.me",
    "status": "created",
    "deployed_at": "2026-03-09T10:00:00Z",
    "updated_at": "2026-03-09T10:00:00Z"
}
```

**错误响应示例：**
```json
// 400 Bad Request
{"detail": "tenant name must be 2-63 characters..."}
{"detail": "tenant name 'admin' is reserved"}
{"detail": "site_package must be a .zip file"}
{"detail": "ZIP entry contains path traversal: ../etc/passwd"}

// 500 Internal Server Error
{"detail": "site deployment failed: ZIP extraction failed: ..."}
{"detail": "nginx config error: nginx config validation failed:\n..."}
```

---

### GET /sites — 列出所有站点

**响应（HTTP 200 OK）：**
```json
{
    "sites": [
        {
            "tenant": "user1",
            "url": "http://user1.deeplumen.me",
            "deployed_at": "2026-03-09T10:00:00Z",
            "updated_at": "2026-03-09T10:05:00Z"
        },
        {
            "tenant": "user2",
            "url": "http://user2.deeplumen.me",
            "deployed_at": "2026-03-09T10:01:00Z",
            "updated_at": "2026-03-09T10:01:00Z"
        }
    ],
    "total": 2
}
```

---

### DELETE /sites/:tenant — 删除站点

**响应：**
- `204 No Content`：删除成功（无响应体）
- `404 Not Found`：租户不存在
- `500 Internal Server Error`：删除失败

---


### GET /health — 健康检查

**响应（HTTP 200 OK）：**
```json
{"status": "ok"}
```

---


## 5. 项目运行

```bash
# 先启动服务
docker compose up -d

# 等待服务就绪后运行演示
bash scripts/demo.sh
```

## 6. 项目参考资料
本项目参考了以下资料：
- [Gin](https://github.com/gin-gonic/gin)
- [Docker SDK for Go](https://github.com/docker/docker-sdk)
- [Nginx](https://github.com/nginx/nginx)
- [Docker Compose](https://github.com/docker/compose)