package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	// 1. Periksa apakah pengguna memberikan argumen yang cukup.
	// os.Args[0] adalah nama program, jadi kita butuh panjang 2 untuk 1 argumen.
	if len(os.Args) < 2 {
		fmt.Println("Penggunaan: go run ifelse_args.go <angka>")
		return // Keluar dari program jika tidak ada argumen
	}

	// 2. Ambil argumen pertama (os.Args[1]) dan konversi ke integer.
	// Perhatikan bagaimana kita mendeklarasikan 'input' dan 'err' di dalam if.
	input, err := strconv.Atoi(os.Args[1])

	// 3. Penanganan error: Periksa apakah konversi berhasil.
	if err != nil {
		fmt.Println("Error: Argumen harus berupa angka yang valid.")
		fmt.Println("Detail error:", err)
		return // Keluar jika ada error
	}

	// 4. Logika utama yang sudah kita perbaiki sebelumnya.
	fmt.Printf("Menganalisis angka: %d\n", input)

	if input == 0 {
		fmt.Println("Hasil: Nilainya adalah 0.")
	} else if input < 0 {
		fmt.Println("Hasil: Nilainya adalah negatif.")
	} else {
		fmt.Println("Hasil: Nilainya adalah positif.")

		// Tambahan: Cek apakah ganjil atau genap untuk angka positif
		if input%2 == 0 {
			fmt.Println("Sifat: Angka genap.")
		} else {
			fmt.Println("Sifat: Angka ganjil.")
		}
	}
}
