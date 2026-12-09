package main

import (
	"fmt"
	"sync"
)

// func sayHello() {
// 	fmt.Println("Hello")
// }

// func main() {
// 	sayHello()
// 	fmt.Println("Main function")
// }

/*
Creating a goroutine using go
*/

// func sayHello() {
// 	fmt.Println("Hello from goroutine")
// }

// func main() {
// 	go sayHello()

// 	fmt.Println("Hello from main")

// 	time.Sleep(time.Second)
// }

// Multiple goroutines

// func task(name string) {
// 	fmt.Println("Running:", name)
// }

// func main() {
// 	go task("Task 1")
// 	go task("Task 2")
// 	go task("Task 3")

// 	time.Sleep(time.Second)
// }

// Goroutine and waitGroup

func task(id int, wg *sync.WaitGroup) {
	defer wg.Done()

	fmt.Println("Task", id, "started")
	fmt.Println("Task", id, "finished")
}

func main() {
	var wg sync.WaitGroup

	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go task(i, &wg)
	}

	wg.Wait()

	fmt.Println("All tasks completed")
}
