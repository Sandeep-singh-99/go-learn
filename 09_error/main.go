package main

import (
	"errors"
	"fmt"
)

func checkAge(age int) error {
	if age < 18 {
		return errors.New("age must be 18 or above")
	}
	return nil
}

func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, fmt.Errorf("Cannot divide by zero")
	}

	return a / b, nil
}

func main() {
	// result, err := divide(10, 0)

	// if err != nil {
	// 	fmt.Println("Error:", err)
	// 	return
	// }

	// fmt.Println(result)

	err := checkAge(15)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Age is valid")
}