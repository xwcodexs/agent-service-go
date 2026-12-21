package notify

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"agent-service-go/internal/model"

	"github.com/segmentio/kafka-go"

	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

// 假 writer：不连真 Kafka，把生产者写出的消息记下来验。
type fakeWriter struct {
	msgs []kafka.Message
	err  error
}

func (f *fakeWriter) WriteMessages(ctx context.Context, msgs ...kafka.Message) error {
	f.msgs = append(f.msgs, msgs...)
	return f.err
}
func (f *fakeWriter) Close() error { return nil }

func TestPublishKeyAndValue(t *testing.T) {
	fw := &fakeWriter{}
	p := &KafkaPublisher{w: fw}
	ev := model.ClaimReviewedEvent{ClaimID: 7, UserID: 42, PolicyID: 3, Status: "已通过", Amount: 600}
	if err := p.PublishClaimReviewed(context.Background(), ev); err != nil {
		t.Fatalf("Publish err = %v", err)
	}
	if len(fw.msgs) != 1 {
		t.Fatalf("写了 %d 条消息，想要 1 条", len(fw.msgs))
	}
	// Key 必须是 user_id 的字符串：同用户同分区保顺序。
	if string(fw.msgs[0].Key) != "42" {
		t.Fatalf("Key = %q，想要 \"42\"（user_id）", fw.msgs[0].Key)
	}
	var got model.ClaimReviewedEvent
	if err := json.Unmarshal(fw.msgs[0].Value, &got); err != nil {
		t.Fatalf("Value 不是合法 JSON: %v", err)
	}
	if got != ev {
		t.Fatalf("Value 拆回 = %+v，想要 %+v", got, ev)
	}
}

// 假 source：按队列发消息，记提交次数。
type fakeSource struct {
	queue   []RawMessage
	commits int
}

func (f *fakeSource) Fetch(ctx context.Context) (RawMessage, error) {
	if len(f.queue) == 0 {
		return RawMessage{}, errors.New("没消息了")
	}
	m := f.queue[0]
	f.queue = f.queue[1:]
	m.commit = func(ctx context.Context) error { f.commits++; return nil }
	return m, nil
}

func eventBytes(t *testing.T, ev model.ClaimReviewedEvent) []byte {
	t.Helper()
	b, err := json.Marshal(ev)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestProcessOneCommitsAfterSuccess(t *testing.T) {
	src := &fakeSource{queue: []RawMessage{{Value: eventBytes(t, model.ClaimReviewedEvent{ClaimID: 7, UserID: 42, Status: "已通过"})}}}
	handled := 0
	c := NewConsumer(src, func(ctx context.Context, ev model.ClaimReviewedEvent) error {
		handled++
		if src.commits != 0 {
			t.Error("处理还没完就提交了 offset，顺序反了")
		}
		return nil
	}, zap.NewNop())
	if err := c.processOne(context.Background()); err != nil {
		t.Fatalf("processOne err = %v", err)
	}
	if handled != 1 || src.commits != 1 {
		t.Fatalf("handled=%d commits=%d，想要 1 和 1", handled, src.commits)
	}
}

func TestProcessOneNoCommitOnHandlerError(t *testing.T) {
	src := &fakeSource{queue: []RawMessage{{Value: eventBytes(t, model.ClaimReviewedEvent{ClaimID: 7})}}}
	c := NewConsumer(src, func(ctx context.Context, ev model.ClaimReviewedEvent) error {
		return errors.New("通知服务挂了")
	}, zap.NewNop())
	if err := c.processOne(context.Background()); err == nil {
		t.Fatal("handler 失败应该返回 error")
	}
	if src.commits != 0 {
		t.Fatal("处理失败还提交了 offset，这条消息就丢了")
	}
}

func TestProcessOneSkipsPoisonMessage(t *testing.T) {
	src := &fakeSource{queue: []RawMessage{{Value: []byte("这不是JSON")}}}
	handled := 0
	c := NewConsumer(src, func(ctx context.Context, ev model.ClaimReviewedEvent) error {
		handled++
		return nil
	}, zap.NewNop())
	if err := c.processOne(context.Background()); err != nil {
		t.Fatalf("毒消息应该跳过不报错，err = %v", err)
	}
	if handled != 0 || src.commits != 1 {
		t.Fatalf("handled=%d commits=%d，想要 0 和 1（跳过毒消息）", handled, src.commits)
	}
}

func TestNotifierDedupes(t *testing.T) {
	core, logs := observer.New(zap.InfoLevel)
	n := NewLogNotifier(zap.New(core))
	ev := model.ClaimReviewedEvent{ClaimID: 7, UserID: 42, Status: "已通过"}
	// 同一条消息来两遍（至少一次的重复），只能通知一遍。
	if err := n.Handle(context.Background(), ev); err != nil {
		t.Fatal(err)
	}
	if err := n.Handle(context.Background(), ev); err != nil {
		t.Fatal(err)
	}
	if logs.Len() != 1 {
		t.Fatalf("通知了 %d 遍，想要 1 遍（幂等没挡住重复）", logs.Len())
	}
}
