package cassandra

import (
	"fmt"
	"net/http"
	"time"

	"github.com/andrews/realtime-analytics/internal/models"
	"github.com/andrews/realtime-analytics/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/gocql/gocql"
)

var Session *gocql.Session

func InitCassandra() {
	if err := services.InitCassandra("127.0.0.1", "analytics"); err != nil {
		panic("Cassandra connection failed: " + err.Error())
	}
	Session = services.CassandraSession()
	if Session == nil {
		panic("Cassandra session is nil")
	}

}

// GetRecentEvents returns the most recent N events (today)
func GetRecentEvents(c *gin.Context) {
	// limit := 10
	day := time.Now().Format("2006-01-02")

	// query := `SELECT event_id, user_id, event_type, page, response_time, created_at
	// 		  FROM events_by_day WHERE day=? LIMIT ?`

	query := `SELECT event_id,user_id, event_type, page, response_time, created_at
          FROM events_by_day_user WHERE day=? LIMIT 10 ALLOW FILTERING`

	iter := Session.Query(query, day).Iter()

	var events []models.Event
	var e models.Event
	var createdAt time.Time

	for iter.Scan(&e.EventID, &e.UserID, &e.EventType, &e.Page, &e.ResponseTime, &createdAt) {
		e.CreatedAt = createdAt.UnixMilli()
		events = append(events, e)
	}

	if err := iter.Close(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, events)
}

// GetEventsByUser returns events for a specific user
// func GetEventsByUser(c *gin.Context) {
// 	userID := c.Param("id")
// 	day := time.Now().Format("2006-01-02")

// 	query := `SELECT event_id, event_type, page, response_time, created_at
// 			  FROM events_by_day WHERE day=? AND user_id=? LIMIT 50`
// 	iter := Session.Query(query, day, userID).Iter()

// 	var events []models.Event
// 	var e models.Event
// 	var createdAt time.Time

// 	for iter.Scan(&e.EventID, &e.EventType, &e.Page, &e.ResponseTime, &createdAt) {
// 		e.UserID = userID
// 		e.CreatedAt = createdAt.UnixMilli()
// 		events = append(events, e)
// 	}

// 	if err := iter.Close(); err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 		return
// 	}

// 	c.JSON(http.StatusOK, events)
// }

func GetEventsByUser(c *gin.Context) {
	userID := c.Param("id")
	day := time.Now().Format("2006-01-02")

	query := `SELECT event_id, event_type, page, response_time, created_at
              FROM events_by_day WHERE day=? AND user_id=? LIMIT 50`
	q := Session.Query(query, day, userID)
	fmt.Println("query =>>",q.Statement())
	if q == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create query"})
		return
	}
	iter := q.Iter()

	var events []models.Event
	var e models.Event
	var createdAt time.Time

	for iter.Scan(&e.EventID, &e.EventType, &e.Page, &e.ResponseTime, &createdAt) {
		e.UserID = userID
		e.CreatedAt = createdAt.UnixMilli()
		events = append(events, e)
	}

	if err := iter.Close(); err != nil {
		fmt.Println("Error closing iterator:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, events)
}

// GetEventsByPage returns events for a specific page
func GetEventsByPage(c *gin.Context) {
	page := c.Param("page")
	day := time.Now().Format("2006-01-02")

	query := `SELECT event_id, user_id, event_type, response_time, created_at
			  FROM events_by_day WHERE day=? AND page=? LIMIT 50`
	iter := Session.Query(query, day, page).Iter()

	var events []models.Event
	var e models.Event
	var createdAt time.Time

	for iter.Scan(&e.EventID, &e.UserID, &e.EventType, &e.ResponseTime, &createdAt) {
		e.Page = page
		e.CreatedAt = createdAt.UnixMilli()
		events = append(events, e)
	}

	if err := iter.Close(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, events)
}

// GetEventsByType returns events for a specific event type
func GetEventsByType(c *gin.Context) {
	eventType := c.Param("type")
	day := time.Now().Format("2006-01-02")

	query := `SELECT event_id, user_id, page, response_time, created_at
			  FROM events_by_day WHERE day=? AND event_type=? LIMIT 50`
	iter := Session.Query(query, day, eventType).Iter()

	var events []models.Event
	var e models.Event
	var createdAt time.Time

	for iter.Scan(&e.EventID, &e.UserID, &e.Page, &e.ResponseTime, &createdAt) {
		e.EventType = eventType
		e.CreatedAt = createdAt.UnixMilli()
		events = append(events, e)
	}

	if err := iter.Close(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, events)
}

func GetSummaryStats(c *gin.Context) {
	stats, err := services.GetSummaryStats(Session)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, stats)
}
