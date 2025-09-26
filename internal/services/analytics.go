package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/gocql/gocql"

	"github.com/andrews/realtime-analytics/internal/models"
)

var (
	cassandraSession *gocql.Session
	redisClient      *redis.Client
	ctx              = context.Background()
)

// InitCassandra initializes Cassandra session
func InitCassandra(host, keyspace string) error {
	cluster := gocql.NewCluster(host)
	cluster.Keyspace = keyspace
	cluster.Consistency = gocql.Quorum

	var err error
	cassandraSession, err = cluster.CreateSession()
	if err != nil {
		return fmt.Errorf("Cassandra connection failed: %w", err)
	}
	return nil
}

func CassandraSession() *gocql.Session {
	return cassandraSession
}

func GetSummaryStats(session *gocql.Session) (models.SummaryStats, error) {
	today := time.Now().Format("2006-01-02")
	stats := models.SummaryStats{}

	// 1. Total events + average response_time
	var total int
	var sumResponse float64

	iter := session.Query(
		"SELECT response_time FROM events_by_day WHERE day = ?",
		today,
	).WithContext(context.Background()).Iter()

	var rt float64
	for iter.Scan(&rt) {
		total++
		sumResponse += rt
	}
	if err := iter.Close(); err != nil {
		return stats, err
	}

	stats.TotalEvents = total
	if total > 0 {
		stats.AvgResponseTime = sumResponse / float64(total)
	}

	// 2. Top page
	pageCounts := map[string]int{}
	iter2 := session.Query(
		"SELECT page FROM events_by_day_page WHERE day = ?",
		today,
	).WithContext(context.Background()).Iter()

	var page string
	for iter2.Scan(&page) {
		pageCounts[page]++
	}
	if err := iter2.Close(); err != nil {
		return stats, err
	}

	maxCount := 0
	for p, c := range pageCounts {
		if c > maxCount {
			maxCount = c
			stats.TopPage = p
		}
	}

	return stats, nil
}

// InitRedis initializes Redis client
func InitRedis(addr string) error {
	redisClient = redis.NewClient(&redis.Options{Addr: addr})
	if _, err := redisClient.Ping(ctx).Result(); err != nil {
		return fmt.Errorf("Redis connection failed: %w", err)
	}
	return nil
}

// SaveEvent saves event into Cassandra and updates Redis
// SaveEvent saves event into Cassandra and updates Redis
func SaveEvent(ev models.Event) error {
	if cassandraSession == nil {
		return errors.New("Cassandra session is nil")
	}

	uuidID, err := gocql.ParseUUID(ev.EventID)
	if err != nil {
		uuidID = gocql.TimeUUID()
	}

	createdAt := time.Unix(0, ev.CreatedAt*int64(time.Millisecond))
	day := createdAt.Format("2006-01-02")

	// Insert into events table
	if err := cassandraSession.Query(
		`INSERT INTO events (event_id, user_id, event_type, page, response_time, created_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		uuidID, ev.UserID, ev.EventType, ev.Page, ev.ResponseTime, createdAt,
	).Exec(); err != nil {
		return fmt.Errorf("Cassandra insert events failed: %w", err)
	}

	// Insert into events_by_day table
	if err := cassandraSession.Query(
		`INSERT INTO events_by_day (day, event_id, user_id, event_type, page, response_time, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		day, uuidID, ev.UserID, ev.EventType, ev.Page, ev.ResponseTime, createdAt,
	).Exec(); err != nil {
		return fmt.Errorf("Cassandra insert events_by_day failed: %w", err)
	}

	// Insert into events_by_day_user table (for GetEventsByUser API)
	if err := cassandraSession.Query(
		`INSERT INTO events_by_day_user (day, user_id, event_id, event_type, page, response_time, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		day, ev.UserID, uuidID, ev.EventType, ev.Page, ev.ResponseTime, createdAt,
	).Exec(); err != nil {
		return fmt.Errorf("Cassandra insert events_by_day_user failed: %w", err)
	}

	// TODO: later, you can also insert into events_by_day_page or events_by_day_type
	// depending on which APIs you need.

	// Update Redis counters
	if err := updateRedis(ev); err != nil {
		return fmt.Errorf("Redis update failed: %w", err)
	}

	return nil
}

// updateRedis updates per-user, per-page, per-event-type counters
func updateRedis(ev models.Event) error {
	if redisClient == nil {
		return errors.New("Redis client is nil")
	}

	userKey := fmt.Sprintf("user:%s:events", ev.UserID)
	if err := redisClient.Incr(ctx, userKey).Err(); err != nil {
		return err
	}

	evTypeKey := fmt.Sprintf("event_type:%s:count", strings.ToLower(ev.EventType))
	if err := redisClient.Incr(ctx, evTypeKey).Err(); err != nil {
		return err
	}

	pageKey := fmt.Sprintf("page:%s:count", strings.ToLower(ev.Page))
	if err := redisClient.Incr(ctx, pageKey).Err(); err != nil {
		return err
	}

	return nil
}
