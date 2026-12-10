package main

import "fmt"

type Person struct {
	Name string
	Age  int
}

type Employee struct {
	Person
	Salary int
}

func main() {
	emp := Employee{
		Person: Person{
			Name: "Sandeep",
			Age:  22,
		},
		Salary: 50000,
	}

	fmt.Println(emp.Name)
	fmt.Println(emp.Age)
	fmt.Println(emp.Salary)
}