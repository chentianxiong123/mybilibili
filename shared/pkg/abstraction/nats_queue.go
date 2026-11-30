package abstraction

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/nats-io/nats.go"
)

// natsQueue 基于 NATS JetStream 的持久化消息队列。
// 每个 topic 映射一个 JetStream stream（file storage，保留 24h）；
// Subscribe 的 group 映射为 durable consumer，各消费组独立游标互不干扰，
// 同一组内多个订阅者按 NATS 负载均衡分摊消费。
type natsQueue struct {
	nc *nats.Conn
	js nats.JetStreamContext
	// deliveries 关联投递 id → *nats.Msg，供 Ack/Nack 延迟确认（FINDING-051：
	// 不再投递前立即 Ack，消息在消费者处理完成后由 Ack 确认）。
	deliveries sync.Map
	deliveryID atomic.Uint64
}

func newNATSQueue(cfg MessageQueueConfig) (*natsQueue, error) {
	url := cfg.NATSURL
	if url == "" {
		url = "nats://127.0.0.1:4222"
	}
	nc, err := nats.Connect(url, nats.Timeout(5*time.Second))
	if err != nil {
		return nil, fmt.Errorf("nats connect: %w", err)
	}
	js, err := nc.JetStream(nats.MaxWait(5 * time.Second))
	if err != nil {
		nc.Close()
		return nil, err
	}
	return &natsQueue{nc: nc, js: js}, nil
}

// ensureStream 懒创建 stream：不存在则建，已存在（并发竞态）则忽略。
func (q *natsQueue) ensureStream(topic string) error {
	name := natsStreamName(topic)
	if _, err := q.js.StreamInfo(name); err == nil {
		return nil
	}
	_, err := q.js.AddStream(&nats.StreamConfig{
		Name:              name,
		Subjects:          []string{topic},
		Storage:           nats.FileStorage,
		Retention:         nats.LimitsPolicy,
		MaxAge:            24 * time.Hour,
		MaxMsgsPerSubject: 100000,
	})
	// FINDING-016 修复：nats-server 对重名 stream 返回 "stream name already in use"（错误码 10058），
	// 原 "already exists" 判断不匹配 → 并发 ensureStream 误报错误。按错误值 + 两种文案判断。
	if err != nil && (errors.Is(err, nats.ErrStreamNameAlreadyInUse) ||
		strings.Contains(err.Error(), "already exists") ||
		strings.Contains(err.Error(), "already in use")) {
		return nil
	}
	return err
}

func natsStreamName(topic string) string {
	return strings.NewReplacer("/", "_", ".", "_", " ", "_").Replace(topic)
}

func (q *natsQueue) Publish(ctx context.Context, topic string, msg Message) error {
	if msg.Topic == "" {
		msg.Topic = topic
	}
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	if err := q.ensureStream(topic); err != nil {
		return err
	}
	_, err = q.js.Publish(topic, data)
	return err
}

func (q *natsQueue) Subscribe(ctx context.Context, topic, group string) (<-chan Message, error) {
	if err := q.ensureStream(topic); err != nil {
		return nil, err
	}
	sub, err := q.js.SubscribeSync(topic,
		nats.Durable(group), nats.ManualAck(), nats.BindStream(natsStreamName(topic)),
		// FINDING-051 修复：有限重投（防止毒消息无限重投）。
		nats.MaxDeliver(3),
	)
	if err != nil {
		return nil, err
	}
	ch := make(chan Message, 100)
	go func() {
		defer close(ch)
		defer sub.Unsubscribe() //nolint:errcheck // defer 关闭,忽略返回
		for {
			select {
			case <-ctx.Done():
				return
			default:
			}
			m, err := sub.NextMsg(1 * time.Second)
			if err != nil {
				if err == nats.ErrTimeout {
					continue
				}
				return
			}
			var msg Message
			if err := json.Unmarshal(m.Data, &msg); err != nil {
				// FINDING-051 修复：畸形消息不再静默丢弃，Nak 重投（MaxDeliver 限次）。
				_ = m.Nak()
				continue
			}
			// FINDING-051 修复：投递前不再立即 Ack；记录投递 id，由消费者处理完成后
			// 显式 Ack/Nack（否则消息重投）。
			deliveryID := q.deliveryID.Add(1)
			key := fmt.Sprintf("%d", deliveryID)
			q.deliveries.Store(key, m)
			msg.ID = key
			select {
			case ch <- msg:
			case <-ctx.Done():
				q.deliveries.Delete(key)
				return
			}
		}
	}()
	return ch, nil
}

func (q *natsQueue) Ack(ctx context.Context, topic string, msg Message) error {
	if msg.ID == "" {
		return nil
	}
	if v, ok := q.deliveries.Load(msg.ID); ok {
		q.deliveries.Delete(msg.ID)
		return v.(*nats.Msg).Ack()
	}
	return nil
}

func (q *natsQueue) Nack(ctx context.Context, topic string, msg Message) error {
	if msg.ID == "" {
		return nil
	}
	if v, ok := q.deliveries.Load(msg.ID); ok {
		q.deliveries.Delete(msg.ID)
		return v.(*nats.Msg).Nak()
	}
	return nil
}
func (q *natsQueue) Enqueue(ctx context.Context, queue string, msg Message, delay time.Duration) error {
	return q.Publish(ctx, queue, msg)
}

func (q *natsQueue) Close() error {
	q.nc.Close()
	return nil
}