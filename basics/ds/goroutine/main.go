package main

import (
	"fmt"
	"sync"
	"time"
)

var dbData = []string{"h", "g", "5", "uu", "9009"}
var wg = sync.WaitGroup{}

func main() {
	now := time.Now()
	for i := 0; i < 100000; i++ {
		wg.Add(1)
		go count()
	}
	wg.Wait()
	fmt.Printf("%v time has been spent", time.Since(now))
}

func count() {
	defer wg.Done()
	res := 0
	for i := 0; i < 10000000; i++ {
		res++
	}
}
