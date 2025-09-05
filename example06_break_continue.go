package main

import "fmt"

func main() {
	fmt.Println("---\nContoh Penggunaan 'continue' ---")
	// Tujuan: Hanya mencetak angka ganjil dari 1 sampai 10.
	for i := 1; i <= 10; i++ {
		// Cek apakah angka saat ini genap.
		if i%2 == 0 {
			// Jika genap, lewati sisa kode di iterasi ini
			// dan langsung lanjut ke iterasi berikutnya (i++).
			continue
		}
		// Baris ini hanya akan tercapai jika 'i' adalah ganjil.
		fmt.Printf("Angka ganjil: %d\n", i)
	}

	fmt.Println("\n---\nContoh Penggunaan 'break' ---")
	// Tujuan: Mencari item tertentu dalam daftar dan berhenti setelah ditemukan.
	daftarBelanja := []string{"roti", "selai", "kopi", "gula", "susu"}
	itemDicari := "gula"

	for _, item := range daftarBelanja {
		fmt.Printf("Mengecek item: %s...\n", item)
		if item == itemDicari {
			fmt.Printf("==> Item '%s' ditemukan! Berhenti mencari.\n", itemDicari)
			// Hentikan seluruh loop karena item sudah ditemukan.
			break
		}
	}

	fmt.Println("Pencarian selesai. Program berlanjut...")
}
