package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"sync"
	"time"
)

type User struct {
	UserId int
	Ans    string
}

func randomUsers() []User {
	users := make([]User, 1000)

	answers := []string{"yes", "no"}

	for i := range users {

		users[i] = User{
			UserId: i + 1,
			Ans:    answers[rand.Intn(2)],
		}
	}
	return users
}

func submitUser(user User, wg *sync.WaitGroup) {
	defer wg.Done()

	// Random delay between 10–1000ms
	delay := time.Duration(rand.Intn(991)+10) * time.Millisecond
	time.Sleep(delay)

	body, err := json.Marshal(user)
	if err != nil {
		fmt.Printf("Error marshalling user %d: %v\n", user.UserId, err)
		return
	}

	resp, err := http.Post("http://localhost:8080/submit", "application/json", bytes.NewBuffer(body))
	if err != nil {
		fmt.Printf("Error posting user %d: %v\n", user.UserId, err)
		return
	}
	defer resp.Body.Close()

	fmt.Printf("User %d submitted | Ans: %s | Delay: %v | Status: %s\n", user.UserId, user.Ans, delay, resp.Status)
}

func main() {

	users := randomUsers()
	var wg sync.WaitGroup

	for _, user := range users {
		wg.Add(1)
		go submitUser(user, &wg)
	}
	wg.Wait()
}
