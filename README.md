# 第 10 章半成品练习（MySQL 与 Redis：你只补核心，重复的我都写好了）

这是《Go 学习讲义》第 10 章的练习，也是讲义的**最后一章**。基底就是你 GitHub 上的 agent-service-go（第 9 章已完成、刚上传的版本）。**脚手架和重复劳动已经全部写好，只留了 3 个核心 TODO**，都在练同一件事。

## 本章目标（一句话）

让产品分类查询走上 **cache-aside（旁路缓存）**：先查 Redis，命中直接返回，未命中才查库、查到再回填。MySQL 切换则是同一份代码的另一条线：GORM 换驱动，查询代码一行不用改。

## 为什么是这章（先说清“为什么”，再动手）

- 你的接口是“读多写少、容忍分钟级延迟”的完美缓存场景：产品分类几个小时才变一次，却可能被反复查询。缓存的意义就一个——**同样的查询，第二次不再打扰数据库**。
- MySQL 和 Redis 都不是“新语言”，只是把第 6–9 章已有的链路（handler→service→repository）各接上一段：MySQL 换掉最底层的驱动，Redis 插进 service 和 repository 之间。
- 本章练完，项目补全阶段（12 月 7 日起）要做的三件事——换 MySQL、加 Redis、写 README——前两件就都有了现成代码，只差装软件和改配置。

## 3 个 TODO 在哪（只补这 3 处，别处不用动）

| # | 文件 | 补什么 | 对照讲义 |
|---|------|--------|----------|
| TODO 1 | `main.go` → `openDatabase` | 按配置选 MySQL/SQLite 驱动 + 配连接池三行 | 10.1 |
| TODO 2 | `internal/cache/product_cache.go` → `GetCategory`（上半）+ `SetCategory`（下半） | 查缓存：Get → 未命中返回 (nil, false) → Unmarshal 解回列表；回填缓存：Marshal 打包 → Set，带 10 分钟过期 | 10.2 |
| TODO 3 | `internal/service/product_service.go` → `ListProductsCached` | cache-aside 拼装：先查缓存 → 未命中查库 → 回填 | 10.2 |

每个 TODO 上方都有分步提示（第几行、为什么、坑在哪）。**建议顺序：先做 TODO 2（cache 包里两小段），再做 TODO 3（拼装），最后做 TODO 1（接线，需要一台 MySQL 才能实测）**——这个顺序就是数据流的方向。

数据流（请求经过谁的手）：

```
客户端 GET /api/v1/products?category=医疗险
  ↓ handler.ListProducts（第 9 章的 2 秒超时 ctx 原样保留）
service.ListProductsCached(ctx, category)              ← TODO 3
  ↓ ① 先问缓存
cache.GetCategory(ctx, category)                        ← TODO 2 上半：命中直接回，不碰数据库
  ↓ ② 未命中才查库
service.ListProductsWithContext(ctx, category)          ← 第 9 章已写好，超时链不断
  ↓ repository.FindByCategoryContext（第 8/9 章已写好，查询代码不用改）
SQLite（默认）或 MySQL（TODO 1 切过去）                ← TODO 1：只换驱动 + 连接池
  ↓ ③ 查到的结果回填缓存
cache.SetCategory(ctx, category, products)              ← TODO 2 下半：10 分钟过期
```

关键一句：**缓存是旁路，不是主路**——Redis 挂了、没配，请求照样走查库那条路返回正确结果，只是慢一点。缓存只能让请求变快，绝不能让请求变错。

## 脚手架已经给你准备好的（不用写，别误删）

- `config.yaml`：多了 `database.driver`（默认 sqlite）、`database.mysql_dsn`、`redis.addr`（默认空 = 不用缓存）。配置加载（`internal/config/config.go`）已经把三个新字段读进来了。
- `main.go`：Redis 接线已写好——`redis.addr` 为空时缓存是 nil，service 每次都查库，和以前一模一样；填了地址才建客户端。
- `internal/model/product.go`：`(status, category)` 联合索引的 tag 已加上——查询条件永远是 `status='active' AND category=?`，索引顺序正好对应两个条件的顺序。AutoMigrate 建表时顺手建好它（动手 2 里只验证，不用再手动建）。
- `go.mod`：`gorm.io/driver/mysql v1.6.0`、`github.com/redis/go-redis/v9 v9.22.0`、`miniredis v2.35.0`（只供测试用）都已加好。注意 go-redis 特意没用最新版——v9.23.0 起要求 Go 1.26，你现在是 Go 1.25.4，升它会把整个项目顶到 1.26，别手痒去 `go get -u`。

## 不用装软件就能练（重要）

- **Redis 不用装**：测试用 miniredis 在内存里模拟一个真 Redis，`go test ./...` 就能验证缓存命中（第二次同分类查询不再查库，测试里数着 repository 的调用次数）。
- **MySQL 不用装**：默认配置还是 SQLite，服务照常跑；TODO 1 的 MySQL 分支只有把 `config.yaml` 里的 `database.driver` 改成 `mysql` 才会走，见下面“动手 2”。
- 所以：**先把 3 个 TODO 做完、测试跑绿，再考虑装 MySQL/Redis**。环境问题卡 30 分钟就先放下，记下来跳过——这是之前定好的规矩。

## 验收（3 条全过才算通关）

```bash
go vet ./...
go build ./...
go test ./...     # 关键：缓存命中测试会数 repository 被调了几次
```

注意：**别急着跑 `go mod tidy`**——TODO 1 没填完之前，main.go 还没 import mysql 驱动，tidy 会把 go.mod 里预加的 mysql 依赖清掉；等填完 TODO 1、import 加上之后再 tidy 就没事了。

1. `go test ./...` 全绿：`TestGetCategoryMissThenHit`、`TestSetCategoryExpires`、`TestListProductsCachedHitsCache`、`TestListProductsCachedWithoutCache` 四个测试都过。
2. `go vet`、`go build` 都过；`go run .` 启动后回归：
   ```bash
   curl "http://localhost:8080/api/v1/products?category=医疗险"
   # 默认 SQLite、无 Redis：仍返回 1 条安心医疗险，行为和第 9 章完全一样
   ```
3. 第 9 章的超时链没被破坏：`DEMO_DELAY_MS=3000 go run .` 再 curl，仍应在 2 秒左右回 500（handler 的 2 秒 ctx 还在，ListProductsCached 内部走的还是带 context 的查库方法）。

## 动手 2：真换 MySQL（做完 TODO 1 之后，另找时间做，不着急）

1. 本机装 MySQL。**Redis 没有官方 Windows 版，MySQL 也推荐用 Docker Desktop**，一条命令：

   ```
   docker run -d --name my-mysql -p 3306:3306 -e MYSQL_ROOT_PASSWORD=password -e MYSQL_DATABASE=insurance mysql:8
   ```

   等十几秒让它初始化完。`config.yaml` 的 `mysql_dsn` 默认就是按这条命令写的（root / password / insurance 库），本机密码不一样就改 DSN。

2. `config.yaml` 里改两行：`database.driver: mysql`，`mysql_dsn` 里的 `password` 换成你自己的密码。
3. 重启服务，种子数据会自动灌一遍（main.go 里 count==0 时灌），curl 回归：两个分类各返回 1 条。
4. 联合索引验证（对照讲义 10.1，这句话本身就是一道面试题的答案）：索引的 tag 已经写在 `model/product.go` 里了，AutoMigrate 建表时自动建好，**不用再手动 CREATE INDEX**，直接验证：

   ```sql
   USE insurance;
   SHOW INDEX FROM products;  -- 应该能看到 idx_products_status_category
   EXPLAIN SELECT * FROM products WHERE status = 'active' AND category = '医疗险';
   ```

   预期：`key` 列是 `idx_products_status_category`，`type` 是 `ref`。诚实提醒：表里只有 2 条数据时，优化器可能觉得全表扫更划算、`key` 显示 NULL——这不是索引没建好，是数据太少走索引不划算；灌几百条数据再 EXPLAIN 就会走索引了。把 EXPLAIN 结果里的 type、key、rows 记下来，写进项目 README——这是简历上能写的一句。

## 动手 3：真接 Redis（装好之后，5 分钟）

1. 本机装 Redis。**没有官方 Windows 版**，别去找 exe 安装包，两条路二选一：

   - **Docker Desktop（推荐）**：

     ```
     docker run -d --name my-redis -p 6379:6379 redis:7-alpine
     ```

     停掉：`docker stop my-redis`；删掉重来：`docker rm my-redis`。
   - **WSL2**：在 WSL2 的 Ubuntu 里 `sudo apt install redis-server`，再 `sudo service redis-server start`。

2. `config.yaml` 里填 `redis.addr: 127.0.0.1:6379`，重启。
3. 同一个分类 curl 两次，验证缓存真的生效。先开演示开关让每次查库慢 500ms，这样效果肉眼可见：

   终端 1：

   ```
   DEMO_DELAY_MS=500 go run .
   ```

   终端 2，同一条 curl 连打两次：

   ```
   curl -w "\n耗时 %{time_total}s\n" "http://localhost:8080/api/v1/products?category=医疗险"
   curl -w "\n耗时 %{time_total}s\n" "http://localhost:8080/api/v1/products?category=医疗险"
   ```

   预期（助手实测，真 Redis 8.12.0）：第一次 **0.504 秒**（走了库，500ms 模拟耗时）；第二次 **0.0009 秒**——缓存命中，库根本没被问到；换个分类（重疾险）第一次又是 **0.503 秒**。两次耗时差出两个数量级，就是缓存生效的证据。

## 口述作业（晚间提问抽，不写代码）

讲义 10.2 末尾的三个词，每个都能落到你的产品查询上讲 3–5 句：

1. **缓存穿透**：有人反复查不存在的分类（比如 `?category=不存在`），缓存里永远没有，每次都打到库上，怎么挡？
2. **缓存击穿**：医疗险这个热点 key 刚好过期那一瞬间，一堆并发请求同时发现缓存没了，一起冲向数据库，怎么挡？
3. **缓存雪崩**：大量 key 在同一时刻过期（比如都是 10 分钟 TTL、同一批写入），怎么让过期时间错开？
4. **连接池三行各是防什么的？**`SetMaxOpenConns` 不设会怎样？`SetConnMaxLifetime` 为什么是 30 分钟不是永久？

## 和之前章节的关系

- 第 7 章：分层还在，cache 是新加的一层，插在 service 和 repository 之间，不破坏分层。
- 第 8 章：并发查 4 个分类的 `FetchByCategories` 还在；缓存是另一个维度的加速（少查库 vs 同时查）。
- 第 9 章：handler 的 2 秒超时 ctx 原样保留，ListProductsCached 内部查库仍走 `FindByCategoryContext`，超时链不断。
- 第 10 章做完，讲义的动手章节全部结束。下一步就是项目补全阶段：README、部署、再加 LLM 问答模块（后端打牢之后的事）。
