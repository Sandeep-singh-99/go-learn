package main

import (
	"fmt"
	"sync"
)

// func main() {
// 	balance := 1000

// 	var wg sync.WaitGroup

// 	wg.Add(2)

// 	go func() {
// 		defer wg.Done()
// 		balance = balance + 500
// 	}()

// 	go func() {
// 		defer wg.Done()
// 		balance = balance - 300
// 	}()

// 	wg.Wait()

// 	fmt.Println(balance)
// }


func main() {
	balance := 1000

	var mu sync.Mutex
	var wg sync.WaitGroup

	wg.Add(2)

	go func() {
		defer wg.Done()
		mu.Lock()
		balance += 500
		mu.Unlock()
	}()

	go func() {
		defer wg.Done()

		mu.Lock()
		balance -= 300
		mu.Unlock()
	}()

	wg.Wait()

	fmt.Println(balance)
}