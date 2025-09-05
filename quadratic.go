package main

import (
	"fmt"
	"math"
)

func main() {
	// Koefisien untuk persamaan kuadrat ax^2 + bx + c = 0
	// Silakan ubah nilai-nilai ini untuk menguji kasus yang berbeda.
	var a, b, c float64 = 1, -3, -4 // Kasus 1: Dua akar nyata (x^2 - 3x - 4 = 0)
	// var a, b, c float64 = 1, -6, 9  // Kasus 2: Satu akar nyata (x^2 - 6x + 9 = 0)
	// var a, b, c float64 = 1, 2, 5   // Kasus 3: Tidak ada akar nyata (x^2 + 2x + 5 = 0)

	fmt.Printf("Menyelesaikan persamaan: %.fx^2 + %.fx + %.f = 0\n", a, b, c)

	// 1. Hitung diskriminan
	discriminant := (b * b) - (4 * a * c)

	// 2. Gunakan if/else if/else berdasarkan nilai diskriminan
	if discriminant > 0 {
		// Dua akar nyata
		root1 := (-b + math.Sqrt(discriminant)) / (2 * a)
		root2 := (-b - math.Sqrt(discriminant)) / (2 * a)
		fmt.Println("Persamaan ini memiliki dua akar nyata:")
		fmt.Printf("Akar 1: %.2f\n", root1)
		fmt.Printf("Akar 2: %.2f\n", root2)

	} else if discriminant == 0 {
		// Satu akar nyata
		root := -b / (2 * a)
		fmt.Println("Persamaan ini memiliki satu akar nyata:")
		fmt.Printf("Akar: %.2f\n", root)

	} else {
		// Tidak ada akar nyata (akar imajiner)
		realPart := -b / (2 * a)
		imaginaryPart := math.Sqrt(-discriminant) / (2 * a)
		fmt.Println("Persamaan ini tidak memiliki akar nyata (akarnya kompleks):")
		fmt.Printf("Akar 1: %.2f + %.2fi\n", realPart, imaginaryPart)
		fmt.Printf("Akar 2: %.2f - %.2fi\n", realPart, imaginaryPart)
	}
}
