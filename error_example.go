
package main

import (
	"errors"
	"fmt"
)

// Fungsi bagi yang akan mengembalikan error jika pembagi adalah nol.
func bagi(a, b float64) (float64, error) {
	if b == 0 {
		// Membuat error baru menggunakan errors.New
		return 0, errors.New("pembagian dengan nol tidak diizinkan")
	}
	return a / b, nil // Sukses, kembalikan hasil dan error 'nil'
}

func main() {
	// Kasus sukses
	hasil, err := bagi(10, 2)
	if err != nil {
		fmt.Printf("Error: %s\n", err)
	} else {
		fmt.Printf("10 / 2 = %.1f\n", hasil)
	}

	// Kasus error
	hasil, err = bagi(10, 0)
	if err != nil {
		// Menggunakan fmt.Errorf untuk membungkus error asli dengan konteks tambahan
		err = fmt.Errorf("gagal melakukan pembagian: %w", err)
		fmt.Printf("Error: %s\n", err)
	} else {
		fmt.Printf("10 / 0 = %.1f\n", hasil)
	}
}
