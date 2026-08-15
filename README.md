# GameForge 游戏开发者协作与灵感管理平台

GameForge 是一套从零实现的 Go + Vue 全栈协作平台。团队可邀请成员、沉淀灵感卡片、评论协作、检索公开内容，并由平台管理员查看脱敏统计和审计记录。私有卡片的标题、正文、评论、活动和统计都遵循同一套服务端权限策略。

## 技术栈

- Go 1.24、Gin、GORM、validator、Zap、Viper
- PostgreSQL 17，版本化 SQL 迁移和 GORM schema 校验
- Vue 3、TypeScript、Vite、Pinia、Element Plus
- bcrypt 密码哈希、短期 JWT + 可撤销且单次消费的刷新令牌

## 目录职责

```text
cmd/server/                    服务装配与优雅停机
internal/config/              Viper 分环境配置
internal/domain/              领域模型、状态机和权限策略
internal/application/         用例编排、事务与端口接口
internal/transport/http/      Gin 路由和请求/响应适配
internal/repository/          内存测试适配器与 PostgreSQL/GORM 实现
internal/service/             密码、令牌、时钟和 ID 适配器
internal/middleware/          request_id、超时、日志、安全头和恢复
internal/platform/demo/       可重复执行的演示数据
migrations/                   PostgreSQL 迁移与索引
api/openapi/                  OpenAPI 3.0 描述
web/                          Vue 3 前端
deploy/                       多架构后端和前端 Dockerfile
```

## 权限矩阵

| 能力 | 平台管理员 | 空间所有者 | 空间管理员 | 成员 | 访客 |
|---|---:|---:|---:|---:|---:|
| 平台用户启停与统计 | 是 | 否 | 否 | 否 | 否 |
| 邀请、移除和修改成员 | 是 | 是 | 是 | 否 | 否 |
| 移交所有权 | 否 | 是 | 否 | 否 | 否 |
| 新建/编辑卡片 | 是 | 是 | 是 | 是 | 否 |
| 查看公开卡片 | 是 | 是 | 是 | 是 | 是 |
| 查看空间卡片 | 是 | 是 | 是 | 是 | 是（加入的空间） |
| 查看私有卡片 | 审核入口按需 | 创建者/负责人 | 仅自己的 | 仅自己的 | 否 |
| 评论和附件 | 跟随卡片权限 | 跟随卡片权限 | 跟随卡片权限 | 跟随卡片权限 | 只读 |

服务端在领域策略和应用层再次校验权限，前端隐藏按钮不视为授权。私有卡片不会通过搜索、统计、热门标签或活动流间接泄露。

## 状态规则

- 卡片：`draft -> published -> archived`，归档后可回到草稿；软删除后不参与查询。
- 邀请：`pending -> accepted/revoked/expired`，仅待处理且未过期邀请可接受。
- 成员：`invited -> active -> left/removed`；所有者不能直接退出，必须先原子移交。
- 刷新令牌：同一令牌只能消费一次；并发重放只有一个请求成功，退出会撤销整个令牌族。
- 写接口：卡片创建要求 `Idempotency-Key`，作用域包含空间、操作者和操作名称。

## 本地启动

```bash
cp .env.example .env
# 修改 JWT_SECRET，并确认 PostgreSQL 已启动
go run ./cmd/server
```

也可以一键启动：

```bash
docker compose up --build
```

- API：`http://localhost:8080`
- 前端：`http://localhost:8081`
- 健康检查：`GET /healthz`
- 就绪检查：`GET /readyz`

仅用于快速演示时，可设置 `ALLOW_IN_MEMORY=true` 并省略 `DATABASE_URL`；生产环境必须使用 PostgreSQL。

## 迁移与演示数据

迁移文件位于 `migrations/`，应用启动时也会执行幂等的 GORM `AutoMigrate`。演示初始化先检查固定管理员邮箱，存在时直接跳过，不覆盖用户数据。

演示账号统一密码：`Gameforge-Demo-2026!`

- `admin@gameforge.local`：平台管理员
- `alice@gameforge.local`：星港工作室所有者
- `bob@gameforge.local`：空间管理员/访客
- `carol@gameforge.local`：像素远征队所有者
- `dave@gameforge.local`：普通成员

数据包含两个团队、五名用户、公开/空间内/私有/草稿/发布卡片、评论和标签。

## API 示例

```bash
curl -s http://localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"alice@gameforge.local","password":"Gameforge-Demo-2026!"}'
```

所有业务 API 位于 `/api/v1`。错误响应固定包含 `error.code`、`error.message`、`error.fields` 和 `error.request_id`；完整契约见 `api/openapi/openapi.yaml`。

## 测试和验证

```bash
go build ./...
go test ./...
go test -race ./...
go vet ./...
npm --prefix web test
npm --prefix web run build
```

核心测试覆盖私有内容隔离、并发刷新令牌、幂等创建、取消传播和所有权原子移交。仓库不提交真实密钥、依赖缓存、构建产物或运行期数据库。

## 安全与可观测性

请求携带超时和 `request_id`；日志为结构化 Zap 日志，不记录密码、令牌或附件正文。中间件提供 panic 恢复、CORS、安全响应头和统一错误格式。附件契约限制大小与 MIME 类型，审计记录登录、权限、成员和内容状态变化。
