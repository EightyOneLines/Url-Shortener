package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
)

const cacheTTL = time.Hour

var rdb *redis.Client

func initCache() {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "localhost:6379"
	}
	rdb = redis.NewClient(&redis.Options{Addr: addr})

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Println("redis unavailable, running without cache:", err)
	}
}

func cacheGet(code string) (string, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	val, err := rdb.Get(ctx, "url:"+code).Result()
	if err == redis.Nil {
		return "", false // plain miss
	}
	if err != nil {
		log.Println("cache get:", err)
		return "", false // Redis problem: treat as a miss
	}
	return val, true
}

func cacheSet(code, url string) {
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	if err := rdb.Set(ctx, "url:"+code, url, cacheTTL).Err(); err != nil {
		log.Println("cache set:", err)
	}
}

func cacheDelete(code string) {
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	if err := rdb.Del(ctx, "url:"+code).Err(); err != nil {
		log.Println("cache del:", err)
	}
}