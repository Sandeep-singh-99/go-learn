package main

import "fmt"

func main() {
	student := map[string]int{
		"Sandeep": 90,
		"Ramesh":  80,
		"Ravi":    70,
	}

	fmt.Println(student)

	value, exists := student["Sandeep"]
	if exists {
		fmt.Println("Value:", value)
	} else {
		fmt.Println("Key does not exist")
	}
}
