package main

import "fmt"

func main() {
	// Slice of strings. Anggap ini seperti daftar belanjaan.
	buah := []string{"Apel", "Pisang", "Ceri", "Durian"}

	fmt.Println("---\n--- Contoh 1: Menggunakan index dan value ---")
	// Pada setiap iterasi, 'i' akan berisi index (0, 1, 2, ...)
	// dan 'namaBuah' akan berisi elemennya ("Apel", "Pisang", ...)
	for i, namaBuah := range buah {
		fmt.Printf("Buah di posisi %d adalah %s\n", i, namaBuah)
	}

	fmt.Println("\n---\n--- Contoh 2: Mengabaikan index dengan '_' ---")
	// Ini adalah cara yang sangat umum jika Anda hanya peduli dengan nilainya.
	// '_' memberitahu Go bahwa kita tidak akan menggunakan variabel index.
	for _, namaBuah := range buah {
		fmt.Printf("Saya suka makan %s\n", namaBuah)
	}
}
