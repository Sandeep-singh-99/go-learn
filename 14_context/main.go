package main

import (
	"context"
	"fmt"
	"time"
)

// func main() {
// 	ctx := context.Background()

// 	fmt.Println(ctx)
// }

func main() {
	ctx, cancel := context.WithCancel(context.Background())

	go func() {
		for {
			select {
			case <-ctx.Done():
				fmt.Println("Goroutine stopped")
				return
			default:
				fmt.Println("Working...")
				time.Sleep(time.Second)
			}
		}
	}()

	time.Sleep(3 * time.Second)

	cancel()

	time.Sleep(time.Second)
}

// context.WithTimeout()

// Automatically cancels the context after a specified duration.

ctx, cancel := context.WithTimeout(
    context.Background(),
    3*time.Second,
)

defer cancel()

select {
case <-time.After(5 * time.Second):
    fmt.Println("Task completed")

case <-ctx.Done():
    fmt.Println("Timeout:", ctx.Err())
}