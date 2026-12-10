package main

import (
	"fmt"
	"reflect"
)

func main() {
	var name string = "Sandeep"
	var age int = 23

	fmt.Println(reflect.TypeOf(name))
	fmt.Println(reflect.ValueOf(name))

	fmt.Println(reflect.TypeOf(age))
	fmt.Println(reflect.ValueOf(age))
}