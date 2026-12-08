package main

import "fmt"

// type Student struct {
// 	Name  string
// 	Age   int
// 	Grade float64
// }

// func main() {
// 	var s1 Student

// 	s1.Name = "Sandeep"
// 	s1.Age = 20
// 	s1.Grade = 90.5

// 	fmt.Println(s1)
// 	fmt.Println(s1.Name)
// 	fmt.Println(s1.Age)
// 	fmt.Println(s1.Grade)
// }

type Student struct {
	Name  string
	Age   int
}

type User struct {
	ID  int
	Name string
	Email string
	IsActive bool
	Salary float64
}

type Employee struct {
	ID int
	Name string
	Department string
	Salary float64
}

type Person struct {
	Name string
	Age int
}

type Address struct {
	city string
	state string
	zipCode string
}

type Company struct {
	Name string
	Address Address
}

func printEmployee(e Employee) {
	fmt.Println("Employee ID:", e.ID)
	fmt.Println("Employee Name:", e.Name)
	fmt.Println("Employee Department:", e.Department)
	fmt.Println("Employee Salary:", e.Salary)
}

func (p Person) printPerson() {
	fmt.Println("Person Name:", p.Name)
	fmt.Println("Person Age:", p.Age)
}

func (p *Person) updateAge() {
	p.Age = 27
}

func main() {
	s1 := Student {
		Name: "Sandeep",
		Age:  20,
	}

	fmt.Println(s1.Name)

	s1.Age = 21

	fmt.Println(s1.Age)

	user := User {
		ID: 1,
		Name: "Sandeep",
		Email: "sandeep@example.com",
		IsActive: true,
		Salary: 50000.0,
	}
	fmt.Println(user)

	employee := Employee {
		ID: 1,
		Name: "Sandeep",
		Department: "Engineering",
		Salary: 60000.0,
	}
	printEmployee(employee)

	person := Person {
		Name: "Sandeep",
		Age: 30,
	}
	person.printPerson()
	person.updateAge()
	person.printPerson()

	company := Company {
		Name: "TechCorp",
		Address: Address {
			city: "San Francisco",
			state: "CA",
			zipCode: "94105",
		},
	}
	fmt.Println(company)
}
