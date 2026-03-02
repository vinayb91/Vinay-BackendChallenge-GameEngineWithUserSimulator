package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/redis/go-redis/v9"
)

type User struct {
	UserId int
	Ans    string
}

type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

var redisClient = redis.NewClient(&redis.Options{
	Addr:     "localhost:6379",
	Password: "", // no password by default
	DB:       0,
})

func SubmitHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "method not allowed"})
	}
	var user User
	json.NewDecoder(r.Body).Decode(&user)
	payload, _ := json.Marshal(user)
	err := redisClient.Publish(context.Background(), "game-engine", payload).Err()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(Response{Success: false, Error: "failed to queue user"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(Response{Success: true, Data: "user recieved"})

}

func main() {

	mux := http.NewServeMux()

	mux.HandleFunc("/submit", SubmitHandler)

	server := http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	fmt.Printf("server is running on port %s \n", server.Addr)

	if err := server.ListenAndServe(); err != nil {
		log.Fatal("exiting server")
	}

}
