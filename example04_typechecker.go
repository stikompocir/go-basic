package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	// Memastikan ada argumen yang diberikan
	if len(os.Args) < 2 {
		fmt.Println("Penggunaan: go run example04_typechecker.go <input>")
		return
	}

	input := os.Args[1]
	fmt.Printf("Menganalisis input: '%s'\n", input)

	// Pola Pengecekan Bertingkat
	// 1. Coba konversi ke integer terlebih dahulu (paling spesifik).
	_, errInt := strconv.Atoi(input)

	if errInt == nil {
		// Jika tidak ada error (errInt adalah nil), berarti itu adalah integer.
		fmt.Println("Tipe terdeteksi: Integer")
	} else {
		// Jika GAGAL jadi integer, kita masuk ke blok else.
		// 2. Sekarang, coba konversi ke float.
		_, errFloat := strconv.ParseFloat(input, 64)

		if errFloat == nil {
			// Jika tidak ada error (errFloat adalah nil), berarti itu float.
			fmt.Println("Tipe terdeteksi: Float")
		} else {
			// Jika GAGAL jadi float juga, berarti itu string biasa.
			fmt.Println("Tipe terdeteksi: String (non-numerik)")
		}
	}
}
