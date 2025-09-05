package main

import "fmt"

func main() {
	// Variabel untuk menyimpan umur
	umur := 20

	fmt.Printf("Umur Anda: %d tahun.\n", umur)

	// Logika if-else untuk memeriksa apakah umur memenuhi syarat (17 tahun atau lebih)
	if umur >= 17 {
		// Blok ini dieksekusi jika kondisi 'true'
		fmt.Println("Status: Anda sudah memenuhi syarat untuk memiliki KTP.")
	} else {
		// Blok ini dieksekusi jika kondisi 'false'
		fmt.Println("Status: Anda belum memenuhi syarat untuk memiliki KTP.")
	}
}
