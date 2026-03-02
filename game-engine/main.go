package main

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/redis/go-redis/v9"
)

type User struct {
	mu     sync.RWMutex
	UserId int
	Ans    string
}

var redisClient = redis.NewClient(&redis.Options{
	Addr:     "localhost:6379",
	Password: "", // no password by default
	DB:       0,
})

func ProcessSub(sub *redis.PubSub) {
	result := make(chan User, 1000)
	go func() {
		for r := range result {
			if r.Ans == "yes" {
				fmt.Println("user won", r.UserId)
				return
			}
		}
	}()
	for msg := range sub.Channel() {
		go func(payload string) {
			var user User
			user.mu.RLock()
			defer user.mu.RUnlock()
			json.Unmarshal([]byte(msg.Payload), &user)

			result <- user

		}(msg.Payload)
	}

	close(result)

}

func main() {

	sub := redisClient.Subscribe(context.Background(), "game-engine")
	fmt.Println("waiting for the game to finish")
	ProcessSub(sub)

}
