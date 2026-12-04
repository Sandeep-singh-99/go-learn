package main

import "fmt"

type Speaker interface {
	Speak() string
}

type Dog struct {}

func (Dog) Speak() string {
	return "Woof!"
}

func main() {
	temperature := 30
	number := complex(3, 4)
	var score uint8 = 95
	var letter byte = 'A'
	var symbol rune = '世'

	var speaker Speaker = Dog {}

	fmt.Println(speaker.Speak())

	subjects := []string{"Math", "Science"}
	subjects = append(subjects, "English")

	marks := map[string]int{
		"Math":    90,
		"Science": 85,
		"English": 95,
	}

	fmt.Println("Subjects:", subjects)
    fmt.Println("English marks:", marks["English"])

	fmt.Printf("Temperature: %d (%T)\n", temperature, temperature)
    fmt.Printf("Score: %d (%T)\n", score, score)
    fmt.Printf("Byte: %d\n", letter)
    fmt.Printf("Rune: %c (%U)\n", symbol, symbol)


	fmt.Println("Complex number:", number)
    fmt.Println("Real part:", real(number))
    fmt.Println("Imaginary part:", imag(number))
}