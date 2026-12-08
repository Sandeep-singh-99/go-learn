package main

import "fmt"

// type Animal interface {
// 	Sound()
// }

// type Dog struct{}

// type Cat struct{}

// func (d Dog) Sound() { // Dog implements Sound()
// 	fmt.Println("Woof!")
// }

// func (c Cat) Sound() { // Cat implements Sound()
// 	fmt.Println("Meow!")
// }

// func main() {
// 	var a Animal

// 	a = Dog{}
// 	a.Sound() // Output: Woof!

// 	a = Cat{}
// 	a.Sound() // Output: Meow!
// }

type Employee interface {
	Work()
	Salary()
}

type Developer struct {}

func (d Developer) Work() {
	fmt.Println("Writing code...")
}

func (d Developer) Salary() {
	fmt.Println("Salary: $5000")
}

func main() {
	var e Employee = Developer{}

	e.Work()   // Output: Writing code...
	e.Salary() // Output: Salary: $5000
}