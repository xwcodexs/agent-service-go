# 安心保 · 保险业务后端（Go）

一个用 Go 写的保险业务后端练习项目：产品查询、保费试算、注册登录、投保建单、理赔审核，带缓存、定时任务和结构化日志。数据均为示例数据，不接真实保险业务。

## 技术栈

- Go 1.25 · Gin · GORM
- MySQL 8（也可切 SQLite 本地跑）· Redis（可选，不配则直查数据库）
- JWT 鉴权 · bcrypt 密码哈希 · zap 结构化日志 · Viper 配置

## 功能与接口

| 接口 | 说明 |
|---|---|
| `GET /api/v1/products?category=` | 按分类查在售产品，走 Redis cache-aside（命中不查库，TTL 10 分钟） |
| `POST /api/v1/premium/calculate` | 保费试算：险种基础费率 × 年龄系数 × 年限系数，服务端校验年龄与年限 |
| `POST /api/v1/auth/register` / `POST /api/v1/auth/login` | 注册 / 登录，返回 JWT；密码 bcrypt 哈希存储 |
| `GET /api/v1/me` | 鉴权中间件验 token 后返回当前用户 |
| `POST /api/v1/policies` | 投保建单：价格由服务端按产品分类重算，不信任前端传价；`Idempotency-Key` 请求头防重复提交（同用户同键返回原单，数据库唯一索引兜底） |
| `GET /api/v1/policies` | 只查本人保单 |
| `POST /api/v1/policies/:id/cancel` | 退保：状态机白名单校验，只有「保障中」可退，其余返回 409 |
| `POST /api/v1/claims` | 提交理赔：校验保单归属、状态与金额 |
| `GET /api/v1/claims` | 只查本人理赔记录 |
| `POST /api/v1/claims/:id/review` | 审核理赔：待审核 → 已通过 / 已拒绝，终态不可再流转 |

后台任务：每小时扫描到期保单（`status = 保障中 AND end_date < 今天`），自动置为「已过期」。

## 设计要点

- **分层**：handler 只做参数绑定与错误翻译，业务判断在 service，数据访问在 repository；判断不下沉到 handler，也不写进 repository。
- **状态机**：保单（保障中 → 已退保 / 已过期）与理赔（待审核 → 已通过 / 已拒绝）都用白名单校验合法流转，非法流转统一返回 409；数值不合法返回 400，查不到或非本人数据返回 404。
- **幂等**：建单先按 `user_id + idempotency_key` 查已有单，命中直接返回原单（200），新建返回 201；并发下靠数据库唯一索引兜底。
- **缓存**：产品分类查询 cache-aside，Redis 未配置或不可用时自动回退查库，缓存只影响速度不影响正确性。另有分布式锁（`SET NX PX` + Lua 校验 value 后解锁）与登录失败限流计数器的实现与测试。
- **并发与超时**：多分类产品并发拉取（goroutine + WaitGroup）；请求链路带 context 超时，下游慢时在时限内返回而不是挂住。
- **可观测**：每个请求生成 / 透传 `X-Request-ID`，zap 结构化日志带 request_id 贯穿。
- **索引**：过期扫描查询建有 `(status, end_date)` 联合索引；产品查询 `(status, category)` 联合索引；用户名与幂等键唯一索引。

## 实测数据（本地验证）

- 四个分类串行拉取约 803ms，并发拉取约 202ms，结果一致，`-race` 无数据竞争报告。
- 产品分类查询开启模拟查库耗时后：首次约 0.505s，缓存命中约 0.001s。
- 过期扫描在 5000 张保单的测试数据上：加联合索引前 EXPLAIN 为全表扫描（`type=ALL, key=NULL`），加索引后走索引（`type=ref`，预计扫描约 100 行）。

## 快速开始

```bash
go test ./...
go run .
```

默认使用 SQLite、无 Redis 即可跑通。切 MySQL / Redis 改 `config.yaml`：

```yaml
server:
  port: 8080
database:
  driver: mysql            # 或 sqlite
  dsn: "app.db"            # sqlite 时用
  mysql_dsn: "user:password@tcp(127.0.0.1:3306)/insurance?charset=utf8mb4&parseTime=True&loc=Local"
redis:
  addr: "127.0.0.1:6379"   # 留空则不启用缓存
jwt:
  secret: "change-me-to-a-long-random-string"
```

启动时自动建表（AutoMigrate），产品表为空时灌入两条示例产品。

## 目录结构

```
main.go                  入口：配置、接线、路由、启动定时任务
internal/
  handler/               HTTP 层：绑定参数、翻译错误码、中间件（鉴权 / request_id / 日志）
  service/               业务层：状态机、幂等、价格重算等判断都在这里
  repository/            数据访问层（GORM）
  model/                 实体与索引定义
  premium/               保费计算（纯函数，含边界测试）
  cache/                 Redis 产品缓存、分布式锁、登录限流
  auth/                  bcrypt 与 JWT
  job/                   保单过期扫描定时任务
  notify/                理赔审核通知：Kafka 生产者/消费者、消费端幂等去重
  config/ logger/        配置加载与日志初始化
```

## 进行中

- Kafka 真实环境联调：代码已完成（生产者以 user_id 为 Key 发事件、消费者处理后提交 offset、消费端幂等去重，未设 `KAFKA_BROKERS` 时整段禁用），待在真实 Kafka 上验证。
