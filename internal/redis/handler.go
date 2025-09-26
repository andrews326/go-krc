// internal/redis/handler.go
package redis

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis"
)

var Ctx = context.Background()

func GetPageCount(c *gin.Context) {
	page := c.Query("name")
	if page == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing page name"})
		return
	}

	count, err := Client.Get(Ctx, "page:"+strings.ToLower(page)+":count").Result()
	if err == redis.Nil {
		count = "0"
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"page": page, "count": count})
}

func GetEventTypeCount(c *gin.Context) {
	eventType := c.Query("name")
	if eventType == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing event type"})
		return
	}

	count, err := Client.Get(Ctx, "event_type:"+strings.ToLower(eventType)+":count").Result()
	if err == redis.Nil {
		count = "0"
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"event_type": eventType, "count": count})
}


