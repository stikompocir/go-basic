package main

import "fmt"

// Fungsi ini menerima sebuah array [3]int.
// Perhatikan bahwa ukuran array (3) adalah bagian dari tipe data.
func ubahArray(arr [3]int) {
	// Mengubah elemen pertama dari array yang diterima fungsi ini.
	arr[0] = 100
	fmt.Printf("Di dalam fungsi ubahArray, array-nya adalah: %v\n", arr)
}

func main() {
	fmt.Println("--- Deklarasi dan Inisialisasi Array ---")

	// Deklarasi array integer dengan ukuran 3. 
	// Secara default, semua elemen akan diinisialisasi dengan nilai nol (0 untuk int).
	var angka [3]int
	fmt.Printf("Array 'angka' (default): %v, Ukuran: %d\n", angka, len(angka))

	// Mengisi nilai ke dalam array menggunakan index.
	angka[0] = 10
	angka[1] = 20
	angka[2] = 30
	// angka[3] = 40 // Ini akan menyebabkan error kompilasi: index out of bounds
	fmt.Printf("Array 'angka' (setelah diisi): %v\n", angka)

	// Deklarasi dan inisialisasi langsung.
	// Ukuran bisa ditentukan secara eksplisit.
	nama := [3]string{"Budi", "Citra", "Doni"}
	fmt.Printf("Array 'nama': %v\n", nama)

	// Biarkan Go yang menghitung ukurannya dengan '...'
	buah := [...]string{"Apel", "Pisang", "Ceri"}
	fmt.Printf("Array 'buah': %v, Ukuran dihitung otomatis: %d\n", buah, len(buah))

	fmt.Println("\n--- Array Bersifat Value Type ---")
	// Kita panggil fungsi ubahArray dengan array 'angka'.
	fmt.Printf("Sebelum memanggil fungsi, array 'angka' adalah: %v\n", angka)
	ubahArray(angka)
	// Periksa kembali nilai array 'angka' setelah fungsi selesai.
	// Nilainya TIDAK berubah, karena fungsi menerima salinan (copy) dari array, bukan array aslinya.
	fmt.Printf("Setelah memanggil fungsi, array 'angka' tetap: %v\n", angka)
}
