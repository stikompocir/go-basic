package main

import "fmt"

func main() {
	// Nilai numerik yang akan kita konversi ke nilai huruf
	nilai := 87.5
	var grade string // Variabel untuk menyimpan hasil nilai huruf

	// Rantai if-else if-else.
	// Program akan berhenti pada kondisi pertama yang 'true' dari atas ke bawah.
	if nilai >= 90 {
		grade = "A"
	} else if nilai >= 80 {
		// Jika nilai 87.5, kondisi di atas (>=90) salah.
		// Program cek kondisi ini: 87.5 >= 80? Benar. 
		// Maka, grade diisi "B" dan sisa rantai (else if, else) diabaikan.
		grade = "B"
	} else if nilai >= 70 {
		grade = "C"
	} else if nilai >= 60 {
		grade = "D"
	} else {
		// Blok 'else' ini adalah penampung untuk semua kasus
		// yang tidak memenuhi kondisi di atasnya (nilai < 60).
		grade = "E"
	}

	fmt.Printf("Nilai angka Anda: %.2f\n", nilai)
	fmt.Printf("Nilai huruf Anda: %s\n", grade)
}
