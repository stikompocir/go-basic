package main

import "fmt"

func main() {
	// Slice dasar kita untuk semua contoh.
	// Ingat index-nya: 0, 1, 2, 3, 4, 5
	huruf := []string{"a", "b", "c", "d", "e", "f"}
	fmt.Printf("Slice Asli: %v, len: %d, cap: %d\n\n", huruf, len(huruf), cap(huruf))

	// --- Contoh 1: s[1:4] ---
	// Mengambil dari index 1 ("b") sampai SEBELUM index 4 ("e").
	// Hasilnya adalah elemen di index 1, 2, dan 3.
	s1 := huruf[1:4]
	fmt.Printf("s[1:4]  => %v, len: %d, cap: %d\n", s1, len(s1), cap(s1))

	// --- Contoh 2: s[:4] (low dihilangkan) ---
	// Jika 'low' dihilangkan, default-nya adalah 0.
	// Sama seperti s[0:4]. Mengambil dari awal sampai SEBELUM index 4.
	s2 := huruf[:4]
	fmt.Printf("s[:4]   => %v, len: %d, cap: %d\n", s2, len(s2), cap(s2))

	// --- Contoh 3: s[4:] (high dihilangkan) ---
	// Jika 'high' dihilangkan, default-nya adalah panjang slice (len).
	// Mengambil dari index 4 sampai akhir slice.
	s3 := huruf[4:]
	fmt.Printf("s[4:]   => %v, len: %d, cap: %d\n", s3, len(s3), cap(s3))

	// --- Contoh 4: s[:] (low dan high dihilangkan) ---
	// Mengambil semuanya. Membuat salinan slice header yang menunjuk ke array yang sama.
	// Berguna untuk membuat copy dari slice yang bisa dimodifikasi tanpa mengubah panjang/kapasitas slice asli.
	s4 := huruf[:]
	fmt.Printf("s[:]    => %v, len: %d, cap: %d\n", s4, len(s4), cap(s4))
}
