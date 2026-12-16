package job

import (
	"context"
	"time"

	"agent-service-go/internal/service"

	"go.uber.org/zap"
)

// ExpiryJob 定时扫描过期保单。main.go 里用 go 启动它，
// 它自己在一个 goroutine 里循环，不挡 HTTP 服务。
type ExpiryJob struct {
	svc      *service.PolicyService
	interval time.Duration
	// TODO 2：加一个 log *zap.Logger 字段，构造函数多收一个参数存进来，
	// scan 里的 log.Printf 换成 j.log.Error / j.log.Info 带字段。
	// main.go 那边把现成的 lg 传进来（README 有改法）。
	log *zap.Logger
}

func NewExpiryJob(svc *service.PolicyService, interval time.Duration, log *zap.Logger) *ExpiryJob {
	return &ExpiryJob{svc: svc, interval: interval, log: log}
}

// Run 先立刻扫一遍，然后每隔 interval 扫一遍，直到 ctx 被取消。
// TODO 2（核心）：把函数体补完。方向：
//  1. 先调一次 j.scan(ctx) 立刻扫（服务刚启动时先补一遍，
//     不用等第一个 interval）。
//  2. time.NewTicker(j.interval) 造一个定时器，记得 defer Stop。
//  3. for + select 同时等两件事：ticker.C 到点了就 scan；
//     ctx.Done() 响了就 return 退出。select 是 Go 并发后半段的
//     核心：多个 channel 谁先有消息处理谁。
//     想想为什么不能用 time.Sleep 循环——Sleep 期间 ctx 取消了，
//     它醒不过来，程序关不干净。
func (j *ExpiryJob) Run(ctx context.Context) {
	j.scan(ctx)
	ticker := time.NewTicker(j.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			j.scan(ctx)
		case <-ctx.Done():
			return
		}
	}

}

func (j *ExpiryJob) scan(ctx context.Context) {
	today := time.Now().Format("2006-01-02")
	n, err := j.svc.ExpirePolicies(ctx, today)
	if err != nil {
		j.log.Error("过期扫描出错", zap.Error(err))
		return
	}
	if n > 0 {
		j.log.Info("过期扫描完成", zap.Int("expired", n))
	}
}
