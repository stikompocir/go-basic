package main

import "fmt"

// iota adalah identifier khusus yang digunakan untuk membuat konstanta
// yang nilainya berurutan secara otomatis.

// Contoh 1: Enum sederhana untuk Hari
// Tipe data 'Hari' adalah alias untuk 'int'
type Hari int

const (
	// iota dimulai dari 0. Jadi, Minggu = 0
	Minggu Hari = iota
	// Setiap baris berikutnya, iota akan bertambah 1 secara otomatis.
	Senin   // 1
	Selasa  // 2
	Rabu    // 3
	Kamis   // 4
	Jumat   // 5
	Sabtu   // 6
)

// Contoh 2: Mengatur nilai awal dan melewati nilai
const (
	// Kita bisa menggunakan iota dalam ekspresi.
	// Di sini, kita mulai dari 1, bukan 0.
	Januari = iota + 1 // 1
	Februari           // 2
	Maret              // 3
)

// Contoh 3: Bitmask untuk Hak Akses
// Tipe data 'HakAkses' adalah alias untuk 'int'
type HakAkses int

const (
	// Menggunakan operator bitwise left shift (<<)
	// Ini akan menghasilkan nilai pangkat 2 (1, 2, 4, 8, ...)
	DapatMembaca HakAkses = 1 << iota // 1 << 0 = 1
	DapatMenulis             // 1 << 1 = 2
	DapatEksekusi            // 1 << 2 = 4
)

func main() {
	fmt.Println("---" + " Contoh 1: Enum Hari ---")
	fmt.Printf("Minggu: %d\n", Minggu)
	fmt.Printf("Senin: %d\n", Senin)
	fmt.Printf("Sabtu: %d\n", Sabtu)

	fmt.Println("\n---" + " Contoh 2: Enum Bulan (dimulai dari 1) ---")
	fmt.Printf("Januari: %d\n", Januari)
	fmt.Printf("Februari: %d\n", Februari)

	fmt.Println("\n---" + " Contoh 3: Bitmask Hak Akses ---")
	fmt.Printf("Dapat Membaca: %d\n", DapatMembaca)
	fmt.Printf("Dapat Menulis: %d\n", DapatMenulis)
	fmt.Printf("Dapat Eksekusi: %d\n", DapatEksekusi)

	// Kita bisa menggabungkan hak akses menggunakan operator bitwise OR (|)
	AksesPenuh := DapatMembaca | DapatMenulis | DapatEksekusi
	fmt.Printf("Akses Penuh (Baca | Tulis | Eksekusi): %d\n", AksesPenuh)

	// Mengecek hak akses menggunakan operator bitwise AND (&)
	AksesSaatIni := DapatMembaca | DapatMenulis // Hanya bisa baca dan tulis
	fmt.Printf("Akses Saat Ini: %d\n", AksesSaatIni)

	// Cek apakah bisa eksekusi
	bisakahEksekusi := AksesSaatIni&DapatEksekusi == DapatEksekusi
	fmt.Printf("Apakah punya hak eksekusi? %t\n", bisakahEksekusi)

	// Cek apakah bisa menulis
	bisakahMenulis := AksesSaatIni&DapatMenulis == DapatMenulis
	fmt.Printf("Apakah punya hak menulis? %t\n", bisakahMenulis)
}
