# SignalGuard 传感器数据质量治理平台

SignalGuard 是一个可离线运行的传感器数据质量治理与异常甄别平台。它注册数据源、传感器、测点和 Schema，对流式或批量观测执行缺失、重复、时间倒挂、越界和分布漂移检测，并把可解释结果连接到评分、异常裁决、隔离复核、安全重处理、日报、下游门禁、血缘和审计。

## 核心语义

- 原始观测是追加式证据。低质量数据只会被标记或隔离，不会静默删除。
- 质量分数 ID 由传感器、事件时间窗口、水位线、已发布规则版本和输入摘要共同决定；相同输入得到相同标识和分值。
- 规则版本必须经过固定样例回放，从 `draft` 进入 `validated` 后才能发布。
- 关联裁决同时考虑传输缺口、时钟偏移和跨传感器共同变化，区分采集故障与真实业务异常。
- 隔离项必须依次经过 `open -> under_review -> approved/rejected`；只有批准项可重处理，且重处理追加新结果版本并保留原始记录。
- 跨传感器窗口使用事件时间，明确排除水位线后的迟到观测。
- 下游消费者配置最低分和降级容忍度，所有放行或阻断都生成可审计访问记录。

## 架构与目录

```text
cmd/server                         进程入口与优雅停机
internal/bootstrap                 依赖装配、迁移和确定性演示数据
internal/config                    环境配置
internal/domain                    领域实体、值对象、状态机与策略
internal/application               注册、接入、检测、评分、裁决、复核、报表和门禁用例
internal/repository/memory         离线演示和单元测试适配器
internal/repository/postgres       pgx/PostgreSQL 生产适配器
internal/transport/http            Gin 路由、参数绑定和稳定错误契约
internal/middleware                request_id、RBAC、安全头、限流、日志和恢复
internal/platform                 可替换时钟、幂等、文件存储和 Outbox
migrations                         版本化 PostgreSQL 迁移与种子租户
api/openapi                        OpenAPI 3.0 文档
web                                Vue 3 + TypeScript + Vite + Pinia + Element Plus 工作台
tests/integration                  PostgreSQL 集成测试
deploy                             容器资源与重启策略
scripts                            本地演示和重复验证入口
```

领域接口定义在调用方的应用包中，依赖通过构造函数注入。没有 `DATABASE_URL` 时服务使用线程安全内存仓储，适合完全离线演示；配置 PostgreSQL 后启动过程会在事务中应用 `migrations/*.up.sql`，业务数据由 pgx 持久化。

## 本地启动

要求 Go 1.24+、Node.js 22+。PostgreSQL 仅在持久化模式下需要。

```bash
cp .env.example .env
go run ./cmd/server
```

另开终端启动前端开发服务器：

```bash
cd web
npm install
npm run dev
```

后端地址为 `http://localhost:8080`，前端地址为 `http://localhost:5173`。生产构建后的前端由 Go 服务直接托管。

确定性演示账号：

- 租户：`demo-tenant`
- 邮箱：`admin@example.local`
- 密码：`SensorDemo2026!`
- 预置数据源：`src-demo`
- 预置传感器：`sensor-demo`
- 预置消费者：`consumer-demo`

演示凭据只用于本地种子数据。真实部署必须替换签名密钥、演示密码和数据库口令。

## Docker Compose

```bash
docker compose up --build
curl http://localhost:8080/healthz
curl http://localhost:8080/readyz
```

Compose 启动应用与 PostgreSQL，等待数据库健康后再启动应用。运行镜像使用 UID 10001 的非 root 用户、只读根文件系统和独立数据卷。Dockerfile 使用官方 Go/Node 多阶段镜像，并通过 `TARGETOS/TARGETARCH` 支持 amd64 和 arm64 构建。

## 接口示例

登录：

```bash
curl -s http://localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"tenant_id":"demo-tenant","email":"admin@example.local","password":"SensorDemo2026!"}'
```

接入观测时必须携带幂等键。重复使用同一键和同一输入会返回原结果；同一键对应不同输入摘要返回冲突：

```bash
curl -s http://localhost:8080/api/v1/observations:ingest \
  -H "Authorization: Bearer $ACCESS_TOKEN" \
  -H 'Content-Type: application/json' \
  -H 'X-Idempotency-Key: demo-batch-20260101-001' \
  -d '{"mode":"batch","observations":[{"id":"obs-demo-2","source_id":"src-demo","sensor_id":"sensor-demo","point_key":"temperature","value":22.8,"unit":"celsius","event_time":"2026-01-01T00:06:00Z","schema_version":1,"result_version":1}]}'
```

所有业务错误采用稳定结构：

```json
{
  "error": {
    "code": "VERSION_CONFLICT",
    "message": "quarantine version conflict",
    "fields": {},
    "request_id": "client-or-generated-request-id"
  }
}
```

完整接口见 `api/openapi/openapi.yaml`，HTTP API 统一位于 `/api/v1`。

## 配置

关键环境变量见 `.env.example`：

- `DATABASE_URL`：留空使用内存模式；设置后使用 PostgreSQL 并自动迁移。
- `TOKEN_SIGNING_KEY`：至少 24 个字符，不得使用示例值上线。
- `REQUEST_TIMEOUT`、`SHUTDOWN_TIMEOUT`：I/O 和停机上限。
- `ACCESS_TOKEN_TTL`、`REFRESH_TOKEN_TTL`：访问与刷新令牌期限。
- `ALLOWED_ORIGIN`：唯一允许的前端来源。
- `RATE_LIMIT_PER_MINUTE`：按客户端地址的分钟限流。
- `MAX_UPLOAD_BYTES`、`DATA_DIRECTORY`：本地 JSON/CSV 文件边界与授权存储目录。

时间在服务端统一存 UTC；前端默认按租户配置的 `Asia/Shanghai` 展示。日志只记录请求关联、路由、状态和耗时，不记录密码、令牌、观测正文或附件内容。

## 测试与验证

```bash
gofmt -l ./cmd ./internal ./tests
go build ./...
go test ./...
go test -race ./...
go vet ./...
cd web && npm test
cd web && npm run typecheck
cd web && npm run build
```

设置 `TEST_DATABASE_URL` 后，`tests/integration` 会实际迁移 PostgreSQL 并验证乐观并发冲突；未设置时只跳过该外部数据库用例。领域测试覆盖评分确定性、五类检测器、规则回放状态机、事件时间水位线、低质量保留、幂等重放、并发竞争、异常裁决、隔离复核、追加式重处理、RBAC 和稳定错误响应。

当前实现限制：本地 Outbox 发布器只把事件元数据写入结构化日志，未连接外部消息系统；文件适配器只允许 JSON/CSV，并要求下载调用方先完成资源权限校验；趋势比较使用当前日结果，跨日基线可由后续报表仓储扩展。所有这些外部边界均保留接口，不需要在线云服务。
