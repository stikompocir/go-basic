package main

import "fmt"

func main() {
	fmt.Println("-- Menghapus Elemen dari Slice --")

	// Slice awal kita
	letters := []string{"A", "B", "C", "D", "E"}
	fmt.Printf("Slice awal: %v\n", letters)

	// 1. Menghapus elemen dari TENGAH (misal, hapus "C" di index 2)
	// Caranya: gabungkan slice SEBELUM index 2 dengan slice SETELAH index 2.
	// append(letters[:2], letters[3:]...)
	// letters[:2] adalah ["A", "B"]
	// letters[3:] adalah ["D", "E"]
	// ... (tiga titik) artinya "tambahkan semua elemen dari slice ini"
	letters = append(letters[:2], letters[3:]...)
	fmt.Printf("Setelah hapus tengah ('C'): %v\n", letters)

	// 2. Menghapus elemen dari AWAL (hapus "A")
	// Ini lebih mudah, cukup buat slice baru yang dimulai dari index 1.
	letters = letters[1:]
	fmt.Printf("Setelah hapus awal ('A'): %v\n", letters)

	// 3. Menghapus elemen dari AKHIR (hapus "E")
	// Buat slice baru yang berisi semua elemen KECUALI yang terakhir.
	letters = letters[:len(letters)-1]
	fmt.Printf("Setelah hapus akhir ('E'): %v\n", letters)

	fmt.Println("\n-- Menyalin Slice dengan Benar (Fungsi copy) --")

	sliceAsli := []int{1, 2, 3}
	
	// Cara yang SALAH jika ingin salinan independen
	// referensiSlice := sliceAsli
	// referensiSlice[0] = 100 // Ini akan mengubah sliceAsli juga!

	// Cara yang BENAR: menggunakan make dan copy
	// 1. Buat slice baru dengan ukuran yang sama
	sliceSalinan := make([]int, len(sliceAsli))
	
	// 2. Salin elemen dari sliceAsli ke sliceSalinan
	copy(sliceSalinan, sliceAsli)

	fmt.Printf("Slice Asli: %v\n", sliceAsli)
	fmt.Printf("Slice Salinan: %v\n", sliceSalinan)

	fmt.Println("\nSekarang kita ubah Slice Asli...")
	sliceAsli[0] = 999

	fmt.Printf("Slice Asli (setelah diubah): %v\n", sliceAsli)
	fmt.Printf("Slice Salinan (TIDAK berubah): %v\n", sliceSalinan)
}
