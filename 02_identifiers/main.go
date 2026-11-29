package main

import "fmt"

const siteName = "example.com"

type Student struct {
	Name string
}

func display() {
	fmt.Println(siteName)
}

func main() {
	var name = "Maria"
	fmt.Println(name)
	var age = 20
	var Age = 25
	display()
	fmt.Println(age)
	fmt.Println(Age)

	_,b := 10, 40
	fmt.Println(b)
}