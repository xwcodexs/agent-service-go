package notify

import (
	"agent-service-go/internal/model"
	"context"
	"encoding/json"

	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

// RawMessage 是一条还没拆包的消息。commit 是"标记这条已处理完"
// 的动作，藏在结构体里，消费者处理完才调它——顺序就是这一章的核心。
type RawMessage struct {
	Key   []byte
	Value []byte

	commit func(ctx context.Context) error
}

// MessageSource 是消费者拉消息的来源，抽成接口同样是为了可测：
// 真实现是下面的 KafkaSource，测试里用假的。
type MessageSource interface {
	Fetch(ctx context.Context) (RawMessage, error)
}

// KafkaSource 脚手架给好：FetchMessage 只拉不提交 offset，
// 提交要等消费者处理完显式调 CommitMessages。
// 对比 Reader.ReadMessage——它拉完自动提交，先标记后处理，
// 处理时崩了消息就丢了，所以这里不用它。
type KafkaSource struct {
	r *kafka.Reader
}

func NewKafkaSource(brokers []string) *KafkaSource {
	return &KafkaSource{r: kafka.NewReader(kafka.ReaderConfig{
		Brokers: brokers,
		Topic:   Topic,
		GroupID: GroupID,
	})}
}

func (s *KafkaSource) Fetch(ctx context.Context) (RawMessage, error) {
	m, err := s.r.FetchMessage(ctx)
	if err != nil {
		return RawMessage{}, err
	}
	return RawMessage{
		Key:   m.Key,
		Value: m.Value,
		commit: func(ctx context.Context) error {
			return s.r.CommitMessages(ctx, m)
		},
	}, nil
}

func (s *KafkaSource) Close() error { return s.r.Close() }

// Handler 处理一条拆好包的审核事件（发通知）。返回 error 表示没处理成。
type Handler func(ctx context.Context, ev model.ClaimReviewedEvent) error

type Consumer struct {
	src     MessageSource
	handler Handler
	log     *zap.Logger
}

func NewConsumer(src MessageSource, handler Handler, log *zap.Logger) *Consumer {
	return &Consumer{src: src, handler: handler, log: log}
}

// Run 一直拉消息处理，直到 ctx 取消或处理失败。脚手架给好：
// 处理失败就停下来返回错误，不跳过——跳过再提交后面的 offset，
// 失败那条就被顺带标记成已处理，等于丢了。停下来重启后，
// Kafka 会从上次提交的位置重发，这就是至少一次。
func (c *Consumer) Run(ctx context.Context) error {
	for {
		if err := c.processOne(ctx); err != nil {
			if ctx.Err() != nil {
				return nil
			}
			c.log.Error("消费失败，停下来等重启重发", zap.Error(err))
			return err
		}
	}
}

// TODO 2（核心）：processOne 处理一条消息。方向，按顺序想：
//  1. 先从 c.src 拉一条。拉失败怎么办？
//  2. 把 Value 的 JSON 字节拆回 ClaimReviewedEvent。
//     拆不开的消息（毒消息）怎么办？不提交的话重启还会卡在它身上，
//     永远过不去——想想该不该记日志后提交跳过它。
//  3. 交给 c.handler 处理。处理失败时，offset 能提交吗？为什么？
//  4. 全部成功后，最后一步才提交 offset。
//
// 这四步的顺序就是复述题第 3 题的答案，写之前先在脑子里过一遍。
func (c *Consumer) processOne(ctx context.Context) error {
	fetch, err := c.src.Fetch(ctx)
	if err != nil {
		return err
	}
	event := model.ClaimReviewedEvent{}
	err = json.Unmarshal(fetch.Value, &event)
	if err != nil {
		c.log.Error(err.Error())
		return fetch.commit(ctx)
	}
	if err := c.handler(ctx, event); err != nil {
		c.log.Error(err.Error())
		return err
	}

	return fetch.commit(ctx)
}
