package model

// ClaimReviewedEvent 是理赔审核结果事件：审核落库后发到 Kafka，
// 通知消费者拿到它再通知用户。字段只带通知需要的，别把整个 Claim 塞进去。
type ClaimReviewedEvent struct {
	ClaimID  int64  `json:"claim_id"`
	UserID   int64  `json:"user_id"`
	PolicyID int64  `json:"policy_id"`
	Status   string `json:"status"` // 已通过 / 已拒绝
	Amount   int    `json:"amount"`
}
