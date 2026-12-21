package service

import (
	"context"
	"log"

	"agent-service-go/internal/model"
)

// ClaimReviewedNotifier 是审核后发通知的出口，service 只认这个接口，
// 不认识 Kafka。main.go 里把 notify.KafkaPublisher 传进来；
// 没配 Kafka 时不传，notifier 是 nil，审核照常走，只是没通知。
type ClaimReviewedNotifier interface {
	PublishClaimReviewed(ctx context.Context, ev model.ClaimReviewedEvent) error
}

// SetNotifier 由 main.go 接线时调用。脚手架给好。
func (s *ClaimService) SetNotifier(n ClaimReviewedNotifier) {
	s.notifier = n
}

// publishReviewed 审核落库后发事件。脚手架给好，想清楚两点：
//  1. 为什么发失败只记日志、不把错误返回给审核接口？
//     审核已经落库了，这时回 500，用户以为没审成，可状态已经变了。
//     真项目里靠本地消息表（outbox）保证不丢，这一章先记日志。
//  2. 为什么在落库之后发、不在之前？先发后落库，落库失败，
//     用户收到"已通过"通知，单子却还是待审核。
func (s *ClaimService) publishReviewed(ctx context.Context, claim *model.Claim) {
	if s.notifier == nil {
		return
	}
	ev := model.ClaimReviewedEvent{
		ClaimID:  claim.ID,
		UserID:   claim.UserID,
		PolicyID: claim.PolicyID,
		Status:   claim.Status,
		Amount:   claim.Amount,
	}
	if err := s.notifier.PublishClaimReviewed(ctx, ev); err != nil {
		log.Printf("理赔审核事件发送失败 claim_id=%d: %v", claim.ID, err)
	}
}
