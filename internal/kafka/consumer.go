// internal/kafka/producer.go
package kafka

import (
    "context"
    "github.com/segmentio/kafka-go"
)

type Producer struct {
    writer *kafka.Writer
}

func NewWriter(brokers []string, topic string) *Producer {
    return &Producer{
        writer: kafka.NewWriter(kafka.WriterConfig{
            Brokers:  brokers,
            Topic:    topic,
            Balancer: &kafka.LeastBytes{},
        }),
    }
}

func (p *Producer) Send(ctx context.Context, data []byte) error {
    return p.writer.WriteMessages(ctx, kafka.Message{Value: data})
}

func (p *Producer) Close() error {
    return p.writer.Close()
}
