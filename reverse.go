// Package main adalah paket utama yang akan dieksekusi.
package main

import (
	"fmt" // Paket untuk fungsionalitas I/O, seperti mencetak ke konsol.
	"os"  // Paket untuk berinteraksi dengan sistem operasi, termasuk argumen baris perintah.
)

// main adalah fungsi utama yang akan dieksekusi saat program dijalankan.
func main() {
	// os.Args adalah sebuah slice of string yang berisi semua argumen yang diberikan
	// saat program dijalankan. os.Args[0] adalah nama program itu sendiri.
	// Kita periksa apakah jumlah argumen tidak sama dengan 2 (nama program + satu string input).
	if len(os.Args) != 2 {
		// Jika tidak, cetak cara penggunaan yang benar dan hentikan program.
		fmt.Println("Usage: go run reverse.go <string>")
		return
	}

	// Ambil string input dari argumen pertama (indeks 1).
	input := os.Args[1]

	// Konversi string menjadi slice of rune.
	// Ini penting untuk menangani karakter Unicode dengan benar,
	// karena sebuah karakter bisa terdiri dari beberapa byte.
	// Bekerja dengan rune memastikan kita membalik karakter, bukan byte.
	runes := []rune(input)

	// Lakukan perulangan untuk membalik slice of runes.
	// i dimulai dari awal, j dimulai dari akhir.
	// Perulangan berhenti ketika i dan j bertemu di tengah.
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		// Tukar posisi rune di indeks i dan j.
		// Ini adalah cara idiomatik di Go untuk menukar dua nilai.
		runes[i], runes[j] = runes[j], runes[i]
	}

	// Konversi kembali slice of runes yang sudah dibalik menjadi string
	// dan cetak hasilnya ke konsol.
	fmt.Println(string(runes))
}
