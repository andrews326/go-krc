// cmd/api/main.go
package main

import (
	"github.com/andrews/realtime-analytics/internal/cassandra"
	"github.com/andrews/realtime-analytics/internal/redis"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	cassandra.InitCassandra() // initialize Cassandra session
	if cassandra.Session == nil {
		panic("Failed to connect to Cassandra")
	}
	defer cassandra.Session.Close()

	redis.Connect() // initialize Redis client
	r := gin.Default()

	r.Use(cors.Default()) // allow API fetches from file or other origins during dev
	r.Static("/dashboard", "./web")

	// Cassandra APIs
	r.GET("/events/recent", cassandra.GetRecentEvents)
	r.GET("/events/user/:id", cassandra.GetEventsByUser)
	r.GET("/events/page/:page", cassandra.GetEventsByPage)
	r.GET("/events/type/:type", cassandra.GetEventsByType)

	r.GET("/stats/page", redis.GetPageCount)
	r.GET("/stats/event-type", redis.GetEventTypeCount)
	
	r.GET("/stats/summary", cassandra.GetSummaryStats)

	r.Run(":3600")
}
