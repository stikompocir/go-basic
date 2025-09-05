package main

import "fmt"

func main() {
	// Data siswa dan mata pelajaran yang mereka ambil.
	// Ini adalah slice of struct, di mana setiap struct punya nama dan slice of string.
	pendaftaranSiswa := []struct {
		nama      string
		pelajaran []string
	}{
		{"Budi", []string{"Fisika", "Kimia", "Biologi"}},
		{"Andi", []string{"Sejarah", "Geografi"}}, // Andi tidak mengambil kelas "coding"
		{"Citra", []string{"Matematika", "Coding", "Bahasa Inggris"}},
		{"Doni", []string{"Seni Rupa", "Musik"}},
	}

	fmt.Println("Mencari siswa yang mengambil pelajaran 'Coding'...")

	// Label 'LoopLuar' untuk loop terluar.
	// Ini memungkinkan kita untuk break atau continue loop terluar dari dalam loop terdalam.
LoopLuar:
	for _, siswa := range pendaftaranSiswa {
		fmt.Printf("\nMemeriksa siswa: %s\n", siswa.nama)

		// Loop dalam untuk setiap pelajaran yang diambil siswa.
		for _, pelajaran := range siswa.pelajaran {
			fmt.Printf("  - Mengecek pelajaran: %s\n", pelajaran)

			if pelajaran == "Coding" {
				fmt.Printf("==> DITEMUKAN! %s mengambil pelajaran 'Coding'.\n", siswa.nama)
				// Hentikan semua proses pencarian, baik loop dalam maupun luar.
				// Kita sudah menemukan apa yang kita cari.
				break LoopLuar
			}
		}
	}

	fmt.Println("\n--- Pencarian Selesai ---")
}
