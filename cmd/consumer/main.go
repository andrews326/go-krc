package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/IBM/sarama"
	"github.com/andrews/realtime-analytics/internal/models"
	"github.com/andrews/realtime-analytics/internal/services"
)

func main() {
	// Init Cassandra
	if err := services.InitCassandra("127.0.0.1", "analytics"); err != nil {
		log.Fatal(err)
	}
	defer services.CassandraSession().Close()
	fmt.Println("✅ Connected to Cassandra")

	// Init Redis
	if err := services.InitRedis("localhost:6379"); err != nil {
		log.Fatal(err)
	}
	fmt.Println("✅ Connected to Redis")

	// Kafka consumer
	brokers := []string{"localhost:9092"}
	consumerGroup := "analytics-consumer"
	topic := "events"

	config := sarama.NewConfig()
	config.Version = sarama.V2_1_0_0
	config.Consumer.Offsets.Initial = sarama.OffsetOldest

	consumer, err := sarama.NewConsumerGroup(brokers, consumerGroup, config)
	if err != nil {
		log.Fatal("Kafka consumer group creation failed:", err)
	}
	defer consumer.Close()
	fmt.Println("✅ Connected to Kafka")

	// Graceful shutdown
	sigchan := make(chan os.Signal, 1)
	signal.Notify(sigchan, os.Interrupt, syscall.SIGTERM)

	handler := &ConsumerGroupHandler{topic: topic}

	go func() {
		for {
			if err := consumer.Consume(context.Background(), []string{topic}, handler); err != nil {
				log.Fatal("Error consuming:", err)
			}
		}
	}()

	<-sigchan
	fmt.Println("👋 Shutting down consumer...")
}

// ConsumerGroupHandler
type ConsumerGroupHandler struct {
	topic string
}

func (h *ConsumerGroupHandler) Setup(sarama.ConsumerGroupSession) error   { return nil }
func (h *ConsumerGroupHandler) Cleanup(sarama.ConsumerGroupSession) error { return nil }
func (h *ConsumerGroupHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for msg := range claim.Messages() {
		var ev models.Event
		if err := json.Unmarshal(msg.Value, &ev); err != nil {
			log.Println("Failed to unmarshal event:", err)
			continue
		}

		if err := services.SaveEvent(ev); err != nil {
			log.Println("❌ Failed to save event:", err)
			continue
		}

		log.Printf("✅ Consumed event: id=%s page=%s type=%s", ev.EventID, ev.Page, ev.EventType)
		session.MarkMessage(msg, "")
	}
	return nil
}
