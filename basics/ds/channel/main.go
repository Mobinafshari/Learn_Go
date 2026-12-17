package main

import (
	"fmt"
	"math/rand"
	"time"
)

var MAX_CHICKEN_PRICE float32 = 5

func main() {
	chickenChannel := make(chan string)
	websites := []string{"snappFood", "tapsiFood", "randomFood"}
	for i := range websites {
		go checkChickenPrice(websites[i], chickenChannel)
	}
	sendMessage(chickenChannel)
}

func checkChickenPrice(website string, c chan string) {
	for {
		time.Sleep(time.Second * 2)
		chickenPrice := rand.Float32() * 20
		if chickenPrice < MAX_CHICKEN_PRICE {
			c <- website
			break
		}
	}
}

func sendMessage(c chan string) {
	fmt.Printf("Found this price : %v", <-c)
}
