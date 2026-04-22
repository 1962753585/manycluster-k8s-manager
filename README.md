# K8s ManyClusterManager

一个轻量级多集群 Kubernetes Web 控制台，聚焦最常用的 `kubectl` 日常操作场景。

## 项目范围

- 仅管理已存在的 Kubernetes 集群
- 集群接入、状态检查与基础概览
- 命名空间增删改查与删除风险评估
- 核心工作负载操作
- Service、ConfigMap、Secret、PVC 管理
- YAML 应用、格式化、导出与直接编辑
- Docker / Docker Compose 独立部署

## 非目标

- CI/CD、镜像仓库或流水线能力
- 指标平台、日志聚合、告警平台
- 细粒度 RBAC 或组织管理
- 集群生命周期管理
- 批量操作或强制删除

## 技术栈

- 后端：Go 1.22+、Gin、`client-go`、SQLite、Zap
- 前端：React 18、TypeScript、Vite、Ant Design 5、Zustand
- 部署：前后端静态资源部署、Docker、Docker Compose

## 当前实现说明

- 当前仓库默认使用 SQLite 作为持久化存储。
- 集群接入凭据会经 AES-256-GCM 加密后写入数据库。
- `docker-compose.yml` 已调整为前后端分离部署：
  - `frontend` 使用 Nginx 提供静态页面
  - `backend` 提供 API
  - SQLite 仍由后端容器通过挂载卷持久化
- 根目录 [Dockerfile](./Dockerfile) 仍保留单镜像部署路径；如果使用 Compose，请优先使用 `Dockerfile.backend`、`Dockerfile.frontend` 和 `docker-compose.yml`。

## 本地开发

### 启动后端

```bash
cd backend
export ENCRYPTION_KEY_HEX=0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
export ENCRYPTION_KEY_VERSION=v1
export SQLITE_PATH=./data/manyclustermanager.db
GOPROXY=https://goproxy.cn,direct go test ./...
go run ./cmd/server
```

默认地址：`http://localhost:8080`

### 启动前端

```bash
cd frontend
npm install
npm run dev
```

默认地址：`http://localhost:5173`

前端开发模式下会通过 Vite 代理把 `/api` 请求转发到本地后端。

## Docker Compose 部署

```bash
docker compose --env-file .env.compose.example config
cp .env.compose.example .env.compose
docker compose --env-file .env.compose up -d --build
```

启动后：

- 前端访问地址：`http://localhost:8080`
- 后端 API 直接暴露地址：`http://localhost:18080`

## 构建发布

### 前端构建

```bash
cd frontend
npm run build
```

### 后端构建

```bash
cd backend
go build -o bin/manyclustermanager ./cmd/server
```

### 仓库内发布脚本

```bash
./scripts/build-release.sh
```

## 验证状态

- 后端编译 / 测试：`GOPROXY=https://goproxy.cn,direct go test ./...`
- 前端构建：`npm run build`
- Docker Compose 配置校验：`docker compose --env-file .env.compose.example config`

已验证项：

- 后端 `go build ./...` 可通过
- 前端生产构建可通过
- Docker Compose 可完成镜像构建、健康检查与容器启动

说明：

- 当前前端尚未提供独立 `npm test` 脚本，因此前端以类型检查和生产构建作为主要验证门槛。
- 若使用 Compose，请不要把真实密钥直接写入仓库文件，建议放在 `.env.compose` 中。

## 环境变量

常用后端环境变量如下：

```bash
APP_ADDR=:8080
APP_ENV=production
SQLITE_PATH=/data/manyclustermanager.db
ENCRYPTION_KEY_HEX=<64位十六进制字符串>
ENCRYPTION_KEY_VERSION=v1
LOG_LEVEL=info
FRONTEND_DIST=/app/empty
```

## 项目文档

- [spec.md](./specs/001-multicluster-mvp/spec.md)
- [plan.md](./specs/001-multicluster-mvp/plan.md)
- [tasks.md](./specs/001-multicluster-mvp/tasks.md)

## 后续建议

- 将命名空间与资源列表的性能优化继续扩展到更多接口
- 为前后端分离部署补充更完整的生产文档
- 如果后续要做多实例部署，再考虑把 SQLite 替换成外部数据库
