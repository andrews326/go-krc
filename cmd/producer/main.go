package main

import (
    "context"
    "encoding/json"
    "fmt"
    "log"
    "math/rand"
    "time"

    "github.com/google/uuid"
    "github.com/andrews/realtime-analytics/internal/kafka"
    "github.com/andrews/realtime-analytics/internal/models"
)

func main() {
    producer := kafka.NewWriter([]string{"localhost:9092"}, "events")
    defer producer.Close()

    eventTypes := []string{"page_view", "click", "purchase"}
    pages := []string{"home", "products", "checkout", "about"}

    rand.Seed(time.Now().UnixNano())

    for i := 0; i < 10; i++ {
        event := models.Event{
            EventID:      uuid.New().String(),
            UserID:       fmt.Sprintf("user_%d", rand.Intn(100)),
            EventType:    eventTypes[rand.Intn(len(eventTypes))],
            Page:         pages[rand.Intn(len(pages))],
            ResponseTime: rand.Float64() * 5,
            CreatedAt:    time.Now().UnixMilli(),
        }

        data, _ := json.Marshal(event)
        if err := producer.Send(context.Background(), data); err != nil {
            log.Println("failed to send message:", err)
        } else {
            log.Printf("Produced event: %s page=%s", event.EventID, event.Page)
        }
        time.Sleep(1 * time.Second)
    }
}
