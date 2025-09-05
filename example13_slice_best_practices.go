package main

import "fmt"

func main() {
	fmt.Println("---> 1. Waspadai Efek Samping 'append' ---")

	// Kita punya slice asli.
	parentSlice := []string{"a", "b", "c", "d", "e"}
	fmt.Printf("Slice Induk Awal: %v, len: %d, cap: %d\n", parentSlice, len(parentSlice), cap(parentSlice))

	// Kita buat slice turunan dari 3 elemen pertama.
	// Kapasitasnya 5, karena ia masih bisa "melihat" sisa dari array induk.
	childSlice := parentSlice[:3] // isinya [a, b, c]
	fmt.Printf("Slice Anak Awal: %v, len: %d, cap: %d\n", childSlice, len(childSlice), cap(childSlice))

	fmt.Println("\nSekarang kita append ke Slice Anak...")
	// Kita append ke childSlice. Karena kapasitasnya masih cukup (5),
	// Go tidak akan membuat array baru. Ia akan menulis di elemen ke-4
	// dari underlying array ASLI.
	childSlice = append(childSlice, "X")

	fmt.Printf("Slice Anak Setelah Append: %v\n", childSlice)
	fmt.Printf("Slice Induk Setelah Anak di-Append (BERUBAH!): %v\n", parentSlice)
	// Elemen "d" di parentSlice tertimpa oleh "X"!

	fmt.Println("\n---> 2. Solusi: Gunakan 'full slice expression' untuk membatasi kapasitas ---")
	parentSlice2 := []string{"a", "b", "c", "d", "e"}
	// Syntax s[low:high:max] membatasi kapasitas slice turunan.
	// Kapasitasnya adalah max - low.
	childSlice2 := parentSlice2[:3:3] // len=3, cap=3
	fmt.Printf("Slice Anak 2 (kapasitas dibatasi): %v, len: %d, cap: %d\n", childSlice2, len(childSlice2), cap(childSlice2))

	// Sekarang jika kita append, Go TERPAKSA membuat array baru karena kapasitas tidak cukup.
	childSlice2 = append(childSlice2, "Y")
	fmt.Printf("Slice Anak 2 Setelah Append: %v\n", childSlice2)
	fmt.Printf("Slice Induk 2 (TETAP AMAN): %v\n", parentSlice2)
}
