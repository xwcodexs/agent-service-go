package main

import (
	"agent-service-go/internal/notify"
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"agent-service-go/internal/cache"
	"agent-service-go/internal/config"
	"agent-service-go/internal/handler"
	"agent-service-go/internal/job"
	"agent-service-go/internal/logger"
	"agent-service-go/internal/model"
	"agent-service-go/internal/repository"
	"agent-service-go/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	cfg, err := config.Load("config.yaml")
	if err != nil {
		log.Fatal("读配置失败:", err)
	}
	if cfg.DatabaseDSN == "" {
		cfg.DatabaseDSN = "insurance.db"
	}

	lg, err := logger.New()
	if err != nil {
		log.Fatal("初始化日志失败:", err)
	}
	defer lg.Sync()

	db, err := openDatabase(cfg)
	if err != nil {
		lg.Fatal("打开数据库失败", zap.Error(err))
	}
	if err := db.AutoMigrate(&model.Product{}, &model.User{}, &model.Policy{}, &model.Claim{}); err != nil {
		lg.Fatal("建表失败", zap.Error(err))
	}

	var count int64
	db.Model(&model.Product{}).Count(&count)
	if count == 0 {
		min1, max1 := 199.0, 999.0
		db.Create(&[]model.Product{
			{Name: "安康重疾险", ClauseName: "安康重大疾病保险条款", Category: "重疾险",
				Insurer: "示例保险公司", MinPremium: &min1, MaxPremium: &max1,
				Highlights: model.StringList{"120 种重大疾病", "等待期 90 天"}, Status: "active"},
			{Name: "安心医疗险", ClauseName: "安心医疗保险条款", Category: "医疗险",
				Insurer:    "示例保险公司",
				Highlights: model.StringList{"住院医疗保障"}, Status: "active"},
		})
	}

	repo := repository.NewProductRepository(db)
	// 第 9 章演示开关（脚手架已给好，不用你写）：默认不开启，服务行为和之前完全一样。
	// 验收 TODO 2 时用环境变量开启：DEMO_DELAY_MS=3000 go run .
	// 开启后每次查询会先模拟耗时 3000ms，用来验证 handler 的 2 秒超时能不能把请求掐断。
	if ms, err := strconv.Atoi(os.Getenv("DEMO_DELAY_MS")); err == nil && ms > 0 {
		repo.Delay = time.Duration(ms) * time.Millisecond
		lg.Info("演示模式：已开启查询模拟耗时", zap.Int("delayMs", ms))
	}

	// 第 10 章缓存接线（脚手架已给好，不用你写）：
	// config.yaml 里 redis.addr 为空 = 不用缓存，pcache 是 nil，service 每次都查库，和以前一模一样；
	// 填了地址才建客户端，service 的 ListProductsCached 才会真的走缓存。
	var pcache *cache.ProductCache
	if cfg.RedisAddr != "" {
		pcache = cache.NewProductCache(cfg.RedisAddr)
		lg.Info("Redis 缓存已开启", zap.String("addr", cfg.RedisAddr))
	}
	svc := service.NewProductServiceWithCache(repo, pcache)
	h := handler.NewProductHandler(svc)

	// 登录模块接线（脚手架已给好，不用你写）：
	// 链路和产品那条完全一样：repository → service → handler，
	// 只是 service 多吃一个 jwtSecret（签 token 的钥匙，config.yaml 里配）。
	userRepo := repository.NewUserRepository(db)
	authSvc := service.NewAuthService(userRepo, cfg.JWTSecret)
	authH := handler.NewAuthHandler(authSvc)
	premiumH := handler.NewPremiumHandler()
	policyRepo := repository.NewPolicyRepository(db)
	policySvc := service.NewPolicyService(policyRepo, repo)
	policyH := handler.NewPolicyHandler(policySvc)
	//claimH := handler.NewClaimHandler(service.NewClaimService(repository.NewClaimRepository(db), policyRepo))
	claimSvc := service.NewClaimService(repository.NewClaimRepository(db), policyRepo)
	claimH := handler.NewClaimHandler(claimSvc)

	r := gin.New()
	r.Use(handler.RequestID(), handler.ZapLogger(lg), handler.ZapRecovery(lg))
	v1 := r.Group("/api/v1")
	h.RegisterRoutes(v1)
	authH.RegisterRoutes(v1)
	premiumH.RegisterRoutes(v1)
	policyH.RegisterRoutes(v1, cfg.JWTSecret)
	claimH.RegisterRoutes(v1, cfg.JWTSecret)
	// /me 挂在 middleware 后面：没带有效 token 的请求到不了 Me，
	// 带了的，middleware 会把 user_id 和 username 放进 context 再放行。
	v1.GET("/me", handler.AuthMiddleware(cfg.JWTSecret), authH.Me)
	lg.Info("server starting", zap.Int("port", cfg.ServerPort))
	go job.NewExpiryJob(policySvc, time.Hour, lg).Run(context.Background())
	if brokers := os.Getenv("KAFKA_BROKERS"); brokers != "" {
		list := strings.Split(brokers, ",")
		pub := notify.NewKafkaPublisher(list)
		defer pub.Close()
		claimSvc.SetNotifier(pub)
		src := notify.NewKafkaSource(list)
		defer src.Close()
		consumer := notify.NewConsumer(src, notify.NewLogNotifier(lg).Handle, lg)
		go consumer.Run(context.Background())
		lg.Info("Kafka 通知已开启", zap.String("brokers", brokers))
	}
	if err := r.Run(fmt.Sprintf(":%d", cfg.ServerPort)); err != nil {
		lg.Fatal("启动失败", zap.Error(err))
	}
}

// openDatabase 按 config.yaml 里 database.driver 选驱动开库。
// GORM 的好处在这里兑现：换库只换驱动这一行，repository 的查询代码一行不用改。
//
// TODO 1（核心）：把 MySQL 分支和连接池补完。对照讲义 10.1。
// 分步提示：
//  1. 在函数开头加 MySQL 分支。先声明、后赋值（别在分支里写 :=）：
//     var db *gorm.DB
//     var err error
//     if cfg.DatabaseDriver == "mysql" {
//     db, err = gorm.Open(mysql.Open(cfg.MySQLDSN), &gorm.Config{})
//     } else {
//     db, err = gorm.Open(sqlite.Open(cfg.DatabaseDSN), &gorm.Config{})
//     }
//     —— 为什么不能写 db, err := ？因为 := 会在 if 的大括号里造出两个
//     只活在大括号里的新变量，外面的公共部分（第 2 步的连接池）就看不见 db 了，
//     编译会报 undefined。先 var 再用 =，两个分支写的是同一个 db。
//     （下面第 2 步的连接池对两个分支都一样，所以别在分支里直接 return，
//     把 db 交给后面的公共部分；或者每个分支各写一份连接池——先选前者，省得抄两遍。）
//     需要补的 import：gorm.io/driver/mysql（go.mod 里依赖已给你加好，直接 import 就能用）。
//     DSN 在 config.yaml 的 database.mysql_dsn 里，config.Load 已经读进 cfg.MySQLDSN 了，
//     你只管用，不用再改配置加载。
//  2. 连接池三行（写在开库成功之后、return 之前，两个分支共用）：
//     sqlDB, err := db.DB()
//     if err != nil { return nil, err }
//     sqlDB.SetMaxOpenConns(50)                  // 最多同时开 50 条连接
//     sqlDB.SetMaxIdleConns(10)                  // 空闲时留 10 条备用
//     sqlDB.SetConnMaxLifetime(30 * time.Minute) // 连接最长活 30 分钟，防 MySQL 侧掐断后还拿着坏连接
//     对照 Java 的 HikariCP：这三行就是连接池的配置，GORM 底层是 database/sql，
//     不显式设就用默认值（MaxOpenConns 不设 = 不限制，高并发下容易把库打满）。
//  3. 现在的占位体：driver=mysql 时直接报错退出——这是故意的，
//     填完之前 MySQL 分支不通，验收会失败；SQLite 分支已经是通的，
//     所以没装 MySQL 也能先做 TODO 2、TODO 3。
func openDatabase(cfg *config.Config) (*gorm.DB, error) {
	// 第 10 章 TODO 1 已填完：先声明、后赋值，两个分支写的是同一个 db，
	// 后面的连接池是公共部分，两个分支共用。
	var db *gorm.DB
	var err error
	if cfg.DatabaseDriver == "mysql" {
		db, err = gorm.Open(mysql.Open(cfg.MySQLDSN), &gorm.Config{})
	} else {
		db, err = gorm.Open(sqlite.Open(cfg.DatabaseDSN), &gorm.Config{})
	}
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败：%w", err)
	}
	// 连接池三行（两个分支共用）：GORM 底层是 database/sql，
	// 不显式设就用默认值（MaxOpenConns 不设 = 不限制，高并发下容易把库打满）。
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(50)                  // 最多同时开 50 条连接
	sqlDB.SetMaxIdleConns(10)                  // 空闲时留 10 条备用
	sqlDB.SetConnMaxLifetime(30 * time.Minute) // 连接最长活 30 分钟，防 MySQL 侧掐断后还拿着坏连接
	return db, nil
}
