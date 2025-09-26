package main

import (
	"fmt"
	"log"
	"time"

	"github.com/andrews/realtime-analytics/internal/cassandra"
	"github.com/gocql/gocql"
)

func main() {
	// Initialize Cassandra
	cassandra.InitCassandra()
	session := cassandra.Session
	if session == nil {
		log.Fatal("Cassandra session is nil")
	}
	defer session.Close()

	fmt.Println("✅ Connected to Cassandra")

	// Read from old table (events_by_day_user_old)
	iter := session.Query(`
		SELECT day, user_id, event_id, event_type, page, response_time, created_at
		FROM events_by_day_user_old_temp
	`).Iter()

	var day, userID, eventType, page string
	var eventID gocql.UUID
	var responseTime float64
	var createdAt time.Time

	count := 0
	for iter.Scan(&day, &userID, &eventID, &eventType, &page, &responseTime, &createdAt) {
		// Insert into new table with composite partition key
		if err := session.Query(`
			INSERT INTO events_by_day_user ((day, user_id), event_id, event_type, page, response_time, created_at)
			VALUES (?, ?, ?, ?, ?, ?)`,
			day, userID, eventID, eventType, page, responseTime, createdAt,
		).Exec(); err != nil {
			log.Println("Failed insert:", err)
			continue
		}
		count++
	}

	if err := iter.Close(); err != nil {
		log.Fatal("Iteration error:", err)
	}

	fmt.Printf("✅ Migration complete: %d rows copied\n", count)
}
