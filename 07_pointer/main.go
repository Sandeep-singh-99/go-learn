package main

import "fmt"

// func main() {
// 	age := 22

// 	age1 := 45

// 	var ptr1 *int

// 	var ptr2 *int

// 	ptr1 = &age1

// 	ptr := &age

// 	*ptr = 30

// 	fmt.Println(age)
// 	fmt.Println(ptr)
// 	fmt.Println(*ptr)

// 	fmt.Println(ptr1)

// 	fmt.Println(ptr2) // Runtime panic: invalid memory address or nil pointer dereference

// 	if ptr2 != nil {
// 		fmt.Println(*ptr2)
// 	}
// }

type Student struct {
	Name string
	Age int
}

func main() {
	s1 := Student{
		Name: "Sandeep",
		Age:  22,
	}

	prt := &s1

	prt.Name = "Ramesh"

	fmt.Println(s1.Name)
	fmt.Println(s1.Age)
}

// Go automatically handles pointer dereferencing for struct field access. You don't need to write (*ptr).Age.