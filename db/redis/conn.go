package redis

import (
	"fmt"

	"github.com/go-redis/redis"
)

var redisClient *redis.Client

func init() {
	redisClient = redis.NewClient(&redis.Options{
		Addr:         "localhost:6379",
		Password:     "", // no password set
		DB:           0,  // use default DB
		PoolSize:     20,
		MinIdleConns: 10,
	})
	_, err := redisClient.Ping().Result()
	if err != nil {
		panic(err)
	}
	fmt.Println("Redis connection established")
}

func GetDB() *redis.Client {
	return redisClient
}

func CloseDB() {
	redisClient.Close()
	// fmt.Println("Redis connection closed")
}
