package main

import "fmt"

func main() {
	input := 10

	if input <= 0 {
		fmt.Println("Negatif, angka inputan adalah ", input)
	} else if input % 2 == 0 {
		fmt.Println("Positif, angka inputannya adalah", input)
	} else if input == 0 {
		fmt.Println("Nilainya adalah 0")
	}
}
