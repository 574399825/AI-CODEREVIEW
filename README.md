# AI CodeReview Pro

基于大语言模型的自动化代码审查平台，深度集成 Git 平台，提供从基础审查到项目级洞察的全面解决方案。

## 功能特性

- **多平台支持**：GitLab、GitHub、Gitee、Gitea
- **多 AI 模型**：DeepSeek、OpenAI、OpenRouter、智谱 AI、Ollama、vLLM、阿里云百炼
- **深度审查**：分析项目全量代码与提交历史
- **IM 通知**：钉钉、企业微信、飞书，支持 @提交者
- **项目模板**：可复用的审查配置与自定义规则
- **数据看板**：趋势图表、开发者行为分析
- **定时报告**：日报/周报/月报自动推送
- **项目哨兵**：自定义指标监控与告警
- **权限管理**：基于角色的访问控制（RBAC）

## 技术栈

| 层级 | 技术 |
|------|------|
| 后端 | Go 1.22 · Gin · GORM · MySQL |
| 前端 | Vue 3 · TypeScript · Element Plus · ECharts |
| 部署 | Docker · Docker Compose · Nginx |

## 快速开始

### Docker 部署（推荐）

```bash
cd docker
cp .env.example .env   # 按需修改环境变量
docker-compose up -d --build
```

- 前端：http://localhost
- 后端 API：http://localhost:8080
- 默认账号：`admin` / `Admin@123456`

### 本地开发

**后端：**
```bash
# 1. 初始化数据库
mysql -u root -p -e "CREATE DATABASE ai_codereview_pro DEFAULT CHARACTER SET utf8mb4;"
mysql -u root -p ai_codereview_pro < migrations/001_init_schema.sql
mysql -u root -p ai_codereview_pro < migrations/002_seed_data.sql

# 2. 修改 config.yaml 中的数据库密码

# 3. 启动
go run cmd/server/main.go
```

**前端：**
```bash
cd frontend
npm install
npm run dev   # http://localhost:5173
```

## 项目结构

```
├── cmd/server/        # 应用入口
├── internal/
│   ├── api/           # 路由、中间件、Handler
│   ├── domain/        # 数据模型
│   ├── repository/    # 数据访问层
│   ├── service/       # 业务逻辑
│   └── infrastructure/
│       ├── git/       # Git 平台适配器
│       ├── ai/        # AI 模型适配器
│       └── im/        # IM 通知适配器
├── pkg/               # 公共包（config/logger/utils）
├── migrations/        # 数据库迁移脚本
├── frontend/          # Vue 3 前端
└── docker/            # Docker 相关配置
```

## Webhook 配置

在 Git 仓库的 Webhook 设置中添加：

```
URL:    http://your-server/webhook/{platform}
        platform: gitlab | github | gitee | gitea
Event:  Push events + Merge Request events
Secret: 与项目中配置的 Webhook 密钥一致
```

> 本地开发可使用 [ngrok](https://ngrok.com) 进行内网穿透。

### Webhook 行为说明（重要）

- **Webhook 只记录变更，不会自动触发审查**：收到事件后会写入 `change_events`，在前端「变更通知」页面由管理员选择“发起审查”。
- **数据库迁移**：如果你是 Docker 部署且 MySQL 已存在数据卷，新增的 `migrations/003_change_events.sql` 不会自动执行，需要手动导入一次。

### 本地用 ngrok 测试 GitHub Webhook（示例）

假设后端在本机 `8080`（Docker 默认 `APP_PORT=8080`）：

```bash
ngrok http 8080
```

把 ngrok 输出的公网地址（`https://xxxx.ngrok-free.dev`）填入 GitHub 仓库 Webhook：

- **Payload URL**：`https://xxxx.ngrok-free.dev/webhook/github`
- **Content type**：`application/json`
- **Secret**：可先留空（不验签）
- **Events**：先选 `Just the push event`（最便于验证）

## 配置说明

主要配置文件为 `config.yaml`，支持通过环境变量覆盖（前缀 `ACR_`）：

| 环境变量 | 说明 |
|----------|------|
| `ACR_DATABASE_HOST` | 数据库地址 |
| `ACR_DATABASE_PASSWORD` | 数据库密码 |
| `ACR_JWT_SECRET` | JWT 签名密钥（生产环境必须修改） |
| `ACR_SERVER_MODE` | `debug` \| `release` |
