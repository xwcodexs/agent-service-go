package notify

import (
	"context"
	"sync"

	"agent-service-go/internal/model"

	"go.uber.org/zap"
)

// LogNotifier 是通知的最小实现：先只打日志，假装发了短信/站内信。
// seen 记处理过的理赔单号，防重复通知。
type LogNotifier struct {
	log  *zap.Logger
	mu   sync.Mutex
	seen map[int64]bool
}

func NewLogNotifier(log *zap.Logger) *LogNotifier {
	return &LogNotifier{log: log, seen: make(map[int64]bool)}
}

// TODO 3（核心小）：Handle 发一条通知。方向：
//  1. 至少一次意味着同一条消息可能来两遍。先查 seen：
//     这张理赔单通知过了吗？通知过就直接返回 nil（不是错误）。
//  2. 没通知过：记进 seen，再打日志。日志带 claim_id、user_id、
//     status 三个字段。
//  3. seen 是 map，消费者以后可能并发处理，读写要加锁——
//     锁加在哪一段？想想第 8 章并发 map 写为什么 fatal。
//
// 边界想一想：seen 在内存里，进程重启就忘了，重启后重发的消息
// 还会再通知一遍。真要防住该把记录存哪？（口述时聊，不用写。）
func (n *LogNotifier) Handle(ctx context.Context, ev model.ClaimReviewedEvent) error {

	n.mu.Lock()
	defer n.mu.Unlock()
	if n.seen[ev.ClaimID] {

		return nil
	}
	n.seen[ev.ClaimID] = true
	n.log.Info("通知用户理赔审核结果",
		zap.Int64("claim_id", ev.ClaimID),
		zap.Int64("user_id", ev.UserID),
		zap.String("status", ev.Status))

	return nil
}
