package main

import "fmt"

// func main() {
// 	ch := make(chan int)

// 	go func() {
// 		ch <- 100
// 	}()

// 	value := <-ch

// 	fmt.Println(value)
// }

// Unbuffered channels


// func sendData(ch chan int) {
// 	fmt.Println("Sending data....")
// 	ch <- 50
// 	fmt.Println("Data sent!")
// }

// func main() {
// 	ch := make(chan int)

// 	go sendData(ch)

// 	value := <-ch

// 	fmt.Println("Received:", value)
// }



// Buffered channels


// func main() {
// 	ch := make(chan int, 3)

// 	ch <- 10
// 	ch <- 20
// 	ch <- 30

// 	fmt.Println(<-ch)
// 	fmt.Println(<-ch)
// 	fmt.Println(<-ch)
// }


// Range over a channel

// func main() {
// 	ch :=  make(chan int)

// 	go func() {
// 		ch <- 10
// 		ch <- 20
// 		ch <- 30

// 		close(ch)
// 	}()

// 	for value := range ch {
// 		fmt.Println(value)
// 	}
// }

// Select Statement

// select lets a goroutine wait on multiple channel operations

func main() {
	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() {
		ch1 <- "Hello"
	}()

	go func() {
		ch2 <- "Go"
	}()

	select {
    case msg1 := <-ch1:
        fmt.Println(msg1)

    case msg2 := <-ch2:
        fmt.Println(msg2)
    }
}