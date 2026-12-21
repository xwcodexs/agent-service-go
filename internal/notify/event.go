// Package notify 是理赔审核通知的异步通道：
// 生产者把审核结果扔进 Kafka 就返回，消费者慢慢拉出来发通知。
// 审核接口不等通知发完，这就是原理页说的解耦 + 异步。
package notify

// Topic 是审核结果消息的分类名，生产者和消费者必须写同一个。
const Topic = "claim-reviewed"

// GroupID 是消费组名：同一组里一条消息只被一个消费者处理，
// 以后加消费者并行提速，靠的就是同组分摊。
const GroupID = "claim-notifier"
