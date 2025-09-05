# Rangkuman Sesi 2: Studi Kasus Variabel, Tipe Data, dan Struktur Kontrol

Dokumen ini merangkum serangkaian contoh praktis yang memperdalam pemahaman tentang variabel, tipe data, dan struktur kontrol `if/else` di Go.

---

## Contoh 1: Kalkulator Umur dari Tanggal Lahir

**Tujuan:** Mengambil input string dari argumen, mem-parsingnya menjadi tipe data `time.Time`, melakukan kalkulasi, dan membuat keputusan berdasarkan hasil kalkulasi tersebut.

**Konsep yang Dipelajari:**
- Mengambil argumen dari baris perintah (`os.Args`).
- Menggunakan paket `time` untuk bekerja dengan tanggal dan waktu.
- Mem-parsing string menjadi `time.Time` dengan layout spesifik Go (`time.Parse`).
- Mendapatkan waktu saat ini (`time.Now()`).
- Logika `if` yang kompleks untuk kalkulasi umur yang akurat.
- Penanganan `error` saat parsing.

### Kode Final (`example01_advanced_age.go`)
```go
package main

import (
	"fmt"
	"os"
	time "time"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Penggunaan: go run example01_advanced_age.go DD-MM-YYYY")
		return
	}

	inputTanggalLahir := os.Args[1]
	layout := "02-01-2006"
	tanggalLahir, err := time.Parse(layout, inputTanggalLahir)

	if err != nil {
		fmt.Println("Error: Format tanggal tidak valid. Gunakan format DD-MM-YYYY.")
		return
	}

	hariIni := time.Now()
	umur := hariIni.Year() - tanggalLahir.Year()

	if hariIni.Month() < tanggalLahir.Month() || (hariIni.Month() == tanggalLahir.Month() && hariIni.Day() < tanggalLahir.Day()) {
		umur--
	}

	fmt.Printf("Umur Anda saat ini adalah %d tahun.\n", umur)

	if umur >= 17 {
		fmt.Println("Status: Anda sudah bisa melakukan perekaman E-KTP.")
	} else {
		fmt.Printf("Status: Anda baru bisa melakukan perekaman E-KTP dalam %d tahun lagi.\n", 17-umur)
	}
}
```

---

## Contoh 2: Validator Login via Command-Line Flag

**Tujuan:** Membuat aplikasi baris perintah (CLI) yang menerima input menggunakan *flags* (misal: `-u`), bukan hanya urutan argumen biasa.

**Konsep yang Dipelajari:**
- Menggunakan paket `flag` untuk parsing argumen baris perintah yang profesional.
- Mendefinisikan flag dengan `flag.String()`.
- Memahami bahwa fungsi `flag` mengembalikan **pointer** (contoh: `*string`).
- Menggunakan `flag.Parse()` untuk memicu proses parsing.
- Menggunakan operator dereference `*` untuk mendapatkan nilai asli dari sebuah pointer.
- Menggunakan `const` untuk nilai yang tidak berubah (praktik yang baik).
- Menggunakan operator `&&` (AND) untuk menggabungkan beberapa kondisi.

### Kode Final (`login_cli.go`)
```go
package main

import (
	"flag"
	"fmt"
)

func main() {
	usernamePtr := flag.String("u", "", "Username untuk login")
	passwordPtr := flag.String("p", "", "Password untuk login")

	flag.Parse()

	const usernameBenar string = "admin"
	const passwordBenar string = "s3cr3tP@ssw0rd"

	if *usernamePtr == usernameBenar && *passwordPtr == passwordBenar {
		fmt.Println("Status: Login Berhasil!")
	} else {
		fmt.Println("Status: Login Gagal. Username atau password salah.")
	}
}
```

---

## Contoh 3: Kalkulator Nilai Huruf

**Tujuan:** Mengkategorikan sebuah nilai ke dalam beberapa kelompok berbeda menggunakan rantai `if-else if-else`.

**Konsep yang Dipelajari:**
- Pentingnya **urutan** dalam rantai `if-else if-else`.
- Program berhenti mengevaluasi pada kondisi `true` pertama yang ditemui.
- Penggunaan blok `else` terakhir sebagai kasus "catch-all" atau default.
- Penggunaan tipe `float64` untuk nilai yang mungkin memiliki desimal.

### Kode Final (`example03_grades.go`)
```go
package main

import "fmt"

func main() {
	nilai := 87.5
	var grade string

	if nilai >= 90 {
		grade = "A"
	} else if nilai >= 80 {
		grade = "B"
	} else if nilai >= 70 {
		grade = "C"
	} else if nilai >= 60 {
		grade = "D"
	} else {
		grade = "E"
	}

	fmt.Printf("Nilai angka Anda: %.2f\n", nilai)
	fmt.Printf("Nilai huruf Anda: %s\n", grade)
}
```

---

## Contoh 4: Pengecek Tipe Argumen

**Tujuan:** Menentukan tipe data dari sebuah input string dengan mencoba mengonversinya ke beberapa tipe berbeda dan menggunakan `error` sebagai penentu alur logika.

**Konsep yang Dipelajari:**
- **Menggunakan `error` sebagai kontrol alur**: Pola yang sangat umum dan kuat di Go.
- Logika `if err == nil` untuk memeriksa keberhasilan sebuah operasi.
- Menggunakan `if/else` bersarang (nested) untuk membuat alur pengecekan bertingkat.
- Menggunakan paket `strconv` (`Atoi` dan `ParseFloat`).
- Menggunakan blank identifier `_` untuk mengabaikan nilai balik yang tidak diperlukan.

### Kode Final (`example04_typechecker.go`)
```go
package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Penggunaan: go run example04_typechecker.go <input>")
		return
	}

	input := os.Args[1]

	_, errInt := strconv.Atoi(input)
	if errInt == nil {
		fmt.Println("Tipe terdeteksi: Integer")
	} else {
		_, errFloat := strconv.ParseFloat(input, 64)
		if errFloat == nil {
			fmt.Println("Tipe terdeteksi: Float")
		} else {
			fmt.Println("Tipe terdeteksi: String (non-numerik)")
		}
	}
}
```
