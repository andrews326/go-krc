package cassandra

import (
	"time"

	"github.com/gocql/gocql"
)

// var Session *gocql.Session

type Event struct {
	ID           gocql.UUID
	UserID       string
	Type         string
	Page         string
	ResponseTime float64
	CreatedAt    time.Time
}

// var cassandra *gocql.Session

// func InitCassandra() error {
// 	cluster := gocql.NewCluster("127.0.0.1")
// 	cluster.Keyspace = "analytics"
// 	cluster.Consistency = gocql.Quorum

// 	var err error
// 	cassandra, err = cluster.CreateSession()
// 	if err != nil {
// 		// Handle error
// 		fmt.Println("Cassandra connection error:", err)
// 	}
// 	return err
// }

// func CassandraSession() *gocql.Session {
// 	return cassandra
// }

// func InsertEvent(ev Event) error {
// 	return Session.Query(`INSERT INTO events (event_id, user_id, event_type, page, response_time, created_at)
//         VALUES (?, ?, ?, ?, ?, ?)`,
// 		ev.ID, ev.UserID, ev.Type, ev.Page, ev.ResponseTime, ev.CreatedAt).Exec()
// }

func InsertEvent(ev Event) error {
	day := ev.CreatedAt.Format("2006-01-02")

	// Insert into base table
	if err := Session.Query(`INSERT INTO events (event_id, user_id, event_type, page, response_time, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		ev.ID, ev.UserID, ev.Type, ev.Page, ev.ResponseTime, ev.CreatedAt).Exec(); err != nil {
		return err
	}

	// Insert into events_by_day
	if err := Session.Query(`INSERT INTO events_by_day (day, event_id, user_id, event_type, page, response_time, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		day, ev.ID, ev.UserID, ev.Type, ev.Page, ev.ResponseTime, ev.CreatedAt).Exec(); err != nil {
		return err
	}

	// Insert into events_by_day_user
	if err := Session.Query(`INSERT INTO events_by_day_user (day, user_id, event_id, event_type, page, response_time, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		day, ev.UserID, ev.ID, ev.Type, ev.Page, ev.ResponseTime, ev.CreatedAt).Exec(); err != nil {
		return err
	}

	// Insert into events_by_day_page
	if err := Session.Query(`INSERT INTO events_by_day_page (day, page, event_id, user_id, event_type, response_time, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		day, ev.Page, ev.ID, ev.UserID, ev.Type, ev.ResponseTime, ev.CreatedAt).Exec(); err != nil {
		return err
	}

	// Insert into events_by_day_type
	if err := Session.Query(`INSERT INTO events_by_day_type (day, event_type, event_id, user_id, page, response_time, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		day, ev.Type, ev.ID, ev.UserID, ev.Page, ev.ResponseTime, ev.CreatedAt).Exec(); err != nil {
		return err
	}

	return nil
}

