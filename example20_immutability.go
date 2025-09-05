package main

import "fmt"

// Untuk menyimulasikan package yang berbeda, kita akan mendefinisikan struct
// dan method-nya di sini, dan `main` akan bertindak seolah-olah ia adalah package luar.

// --- Tipe Immutable: KonfigurasiAplikasi ---

// Perhatikan semua field diawali huruf kecil (unexported).
// Artinya, field ini tidak bisa diakses langsung dari fungsi `main`.
type KonfigurasiAplikasi struct {
	port        int
	apiKey      string
	debugMode   bool
}

// 1. Fungsi Konstruktor (Constructor)
// Ini adalah satu-satunya cara untuk membuat instance `KonfigurasiAplikasi` yang valid.
func NewKonfigurasiAplikasi(port int, apiKey string, debugMode bool) KonfigurasiAplikasi {
	return KonfigurasiAplikasi{
		port:      port,
		apiKey:    apiKey,
		debugMode: debugMode,
	}
}

// 2. Method Pengambil (Getters)
// Menyediakan akses hanya-baca (read-only) ke field.
func (k KonfigurasiAplikasi) Port() int {
	return k.port
}

func (k KonfigurasiAplikasi) ApiKey() string {
	return k.apiKey
}

func (k KonfigurasiAplikasi) IsDebugMode() bool {
	return k.debugMode
}

// 3. Method "Wither" untuk "mengubah" data
// Method ini tidak mengubah konfigurasi asli, tapi mengembalikan SALINAN BARU
// dengan nilai yang telah diubah.
func (k KonfigurasiAplikasi) WithPort(newPort int) KonfigurasiAplikasi {
	// Buat instance baru dengan menyalin nilai lama dan menimpa yang baru.
	return KonfigurasiAplikasi{
		port:      newPort, // nilai baru
		apiKey:    k.apiKey,  // salin nilai lama
		debugMode: k.debugMode, // salin nilai lama
	}
}

func main() {
	// Membuat konfigurasi awal. Objek `konfigAsli` ini akan efektif menjadi immutable.
	konfigAsli := NewKonfigurasiAplikasi(8080, "xyz-123-abc", false)

	fmt.Printf("Konfigurasi Asli -> Port: %d, Debug: %v\n", konfigAsli.Port(), konfigAsli.IsDebugMode())

	// Mencoba mengubah field secara langsung akan menyebabkan error kompilasi.
	// Baris di bawah ini jika di-uncomment akan gagal:
	// konfigAsli.port = 9090  // Error: konfigAsli.port is not exported

	// "Mengubah" port. Sebenarnya, ini membuat objek konfigurasi yang sama sekali baru.
	konfigBaru := konfigAsli.WithPort(9090)

	fmt.Printf("Konfigurasi Baru  -> Port: %d, Debug: %v\n", konfigBaru.Port(), konfigBaru.IsDebugMode())

	// Membuktikan bahwa objek asli sama sekali tidak berubah.
	fmt.Printf("Konfigurasi Asli (setelah membuat yg baru) -> Port: %d, Debug: %v\n", konfigAsli.Port(), konfigAsli.IsDebugMode())

	// Ini sangat berguna karena kita bisa dengan aman memberikan `konfigAsli` ke bagian lain
	// dari program kita (misalnya ke goroutine lain) tanpa khawatir nilainya akan diubah
	// secara tidak terduga.
}
