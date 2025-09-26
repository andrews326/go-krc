package redis

import (
    "context"
    "github.com/go-redis/redis/v8"
    "strings"
)

var Client *redis.Client
var ctx = context.Background()

func Connect() error {
    Client = redis.NewClient(&redis.Options{
        Addr: "localhost:6379",
    })
    _, err := Client.Ping(ctx).Result()
    return err
}

func UpdateCounters(ev map[string]string) error {
    // example: ev["user"], ev["page"], ev["type"]
    if err := Client.Incr(ctx, "user:"+ev["user"]+":events").Err(); err != nil {
        return err
    }
    if err := Client.Incr(ctx, "page:"+strings.ToLower(ev["page"])+":count").Err(); err != nil {
        return err
    }
    if err := Client.Incr(ctx, "event_type:"+strings.ToLower(ev["type"])+":count").Err(); err != nil {
        return err
    }
    return nil
}
