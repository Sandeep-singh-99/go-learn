package main

import "fmt"

func Add[T int | float64](a T, b T) T {
    return a + b
}

func Print[T any](value T) {
    fmt.Println(value)
}

func main() {
    fmt.Println(Add(10, 20))
    fmt.Println(Add(10.5, 20.5))

	Print(100)
    Print("Golang")
    Print(true)
}