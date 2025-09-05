package main

import "fmt"

// Fungsi ini menerima sebuah slice []int.
// Perhatikan, tidak ada angka di dalam kurung siku.
func ubahSlice(s []int) {
	// Mengubah elemen pertama dari slice.
	s[0] = 1000
	fmt.Printf("Di dalam fungsi ubahSlice, slice-nya adalah: %v\n", s)
}

func main() {
	fmt.Println("---")

	// Membuat array sebagai dasar untuk slice kita.
	angkaPrima := [6]int{2, 3, 5, 7, 11, 13}

	// Membuat slice dari array.
	// s := angkaPrima[1:4] berarti:
	// - Mulai dari index 1 (elemen ke-2, yaitu 3)
	// - Sampai sebelum index 4 (elemen ke-5, yaitu 11)
	var s []int = angkaPrima[1:4]
	fmt.Printf("Slice s: %v\n", s)
	fmt.Printf("Length (panjang): %d\n", len(s)) // Ada 3 elemen: 3, 5, 7
	fmt.Printf("Capacity (kapasitas): %d\n", cap(s)) // Kapasitasnya 5, karena underlying array masih punya ruang sampai akhir (3, 5, 7, 11, 13)

	fmt.Println("\n---")
	fmt.Printf("Array asli sebelum diubah: %v\n", angkaPrima)
	// Mengubah elemen slice akan mengubah array aslinya.
	s[0] = 99
	fmt.Printf("Array asli SETELAH slice diubah: %v\n", angkaPrima)
	fmt.Printf("Slice s setelah diubah: %v\n", s)

	fmt.Println("\n---")
	// Membuat slice baru untuk demonstrasi fungsi
	angkaUntukFungsi := []int{10, 20, 30}
	fmt.Printf("Sebelum memanggil fungsi, slice-nya adalah: %v\n", angkaUntukFungsi)
	ubahSlice(angkaUntukFungsi)
	// Nilai slice ikut berubah! Karena fungsi menerima referensi ke data yang sama.
	fmt.Printf("Setelah memanggil fungsi, slice-nya menjadi: %v\n", angkaUntukFungsi)

	fmt.Println("\n---")
	var buah []string
	fmt.Printf("Slice buah awal: %v, len: %d, cap: %d\n", buah, len(buah), cap(buah))
	// Menambah elemen
	buah = append(buah, "Apel")
	fmt.Printf("Setelah append 1: %v, len: %d, cap: %d\n", buah, len(buah), cap(buah))
	buah = append(buah, "Pisang", "Ceri")
	fmt.Printf("Setelah append 2: %v, len: %d, cap: %d\n", buah, len(buah), cap(buah))
	// Saat append melebihi kapasitas, Go akan membuat array baru yang lebih besar
	// dan menyalin semua elemen lama ke sana. Kapasitas biasanya akan digandakan.
	buah = append(buah, "Durian", "Nanas")
	fmt.Printf("Setelah append 3: %v, len: %d, cap: %d\n", buah, len(buah), cap(buah))
}
