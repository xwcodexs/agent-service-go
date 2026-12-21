package notify

import (
	"agent-service-go/internal/model"
	"context"
	"encoding/json"
	"strconv"

	"github.com/segmentio/kafka-go"
)

// messageWriter 是生产者真正用到的那一小块能力，抽成接口是为了
// 没起真 Kafka 时也能用假实现测逻辑（和 repository 接口一个套路）。
type messageWriter interface {
	WriteMessages(ctx context.Context, msgs ...kafka.Message) error
	Close() error
}

// KafkaPublisher 是生产者：把审核事件发到 Topic。
type KafkaPublisher struct {
	w messageWriter
}

// NewKafkaPublisher 脚手架给好。两个配置想清楚为什么这么设：
//   - Balancer 用 Hash：按消息 Key 哈希选分区，同一个 Key 进同一分区。
//   - RequiredAcks 用 RequireAll：等所有副本都存好才算发成功。
//     单节点时只有一个副本，RequireAll 也就退化成等它自己——
//     这是单节点的边界，生产多副本时才真正防丢。
func NewKafkaPublisher(brokers []string) *KafkaPublisher {
	return &KafkaPublisher{w: &kafka.Writer{
		Addr:         kafka.TCP(brokers...),
		Topic:        Topic,
		Balancer:     &kafka.Hash{},
		RequiredAcks: kafka.RequireAll,
	}}
}

func (p *KafkaPublisher) Close() error { return p.w.Close() }

// TODO 1（核心）：PublishClaimReviewed 把一条审核事件发出去。方向：
//  1. 事件是结构体，Kafka 只认字节。先用什么把它变成 JSON 字节？
//     （保单模块里 Marshal/Unmarshal 那对老朋友。）
//  2. 消息 Key 填什么，才能让同一个用户的审核消息进同一分区、
//     保持顺序？想想原理页第 4 节，Key 是字节，数字要先转字符串。
//  3. 组装 kafka.Message{Key: ..., Value: ...} 交给 p.w 写出去，
//     错误原样返回，别吞。
//
// 想不出来再找小徐要下一档提示，别直接搜答案抄。
func (p *KafkaPublisher) PublishClaimReviewed(ctx context.Context, ev model.ClaimReviewedEvent) error {
	marshal, err := json.Marshal(ev)
	if err != nil {
		return err
	}

	err = p.w.WriteMessages(ctx, kafka.Message{Key: []byte(strconv.FormatInt(ev.UserID, 10)), Value: marshal})

	if err != nil {
		return err
	}
	return nil

}
