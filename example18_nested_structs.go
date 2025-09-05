package main

import "fmt"

// --- Contoh 1: Nested Struct (Komposisi) ---

// Definisikan struct dasar untuk informasi kontak
type InfoKontak struct {
	Email   string
	Telepon string
}

// Struct Karyawan "memiliki" sebuah InfoKontak.
// Ini adalah hubungan "has-a".
type Karyawan struct {
	Nama   string
	Posisi string
	Kontak InfoKontak // Field 'Kontak' adalah sebuah struct InfoKontak
}

// --- Contoh 2: Embedded Struct (Embedding) ---

// Definisikan struct dasar untuk atribut dasar seseorang
type Orang struct {
	Nama string
	Umur int
}

// Method yang melekat pada struct Orang
func (o Orang) Sapa() {
	fmt.Printf("Halo, nama saya %s dan umur saya %d tahun.\n", o.Nama, o.Umur)
}

// Struct Manajer me-"embed" struct Orang.
// Ini bisa dianggap sebagai hubungan "is-a" (seorang Manajer adalah seorang Orang).
type Manajer struct {
	Orang      // Embedded struct (tanpa nama field)
	Posisi     string
	Departemen string
}

func main() {
	fmt.Println("--- 1. Contoh Nested Struct ---")
	// Membuat instance dari Karyawan
	karyawan1 := Karyawan{
		Nama:   "Budi",
		Posisi: "Software Engineer",
		Kontak: InfoKontak{
			Email:   "budi.engineer@example.com",
			Telepon: "08123456789",
		},
	}

	// Untuk mengakses data kontak, kita harus melalui field 'Kontak'
	fmt.Printf("Nama Karyawan: %s\n", karyawan1.Nama)
	fmt.Printf("Email Karyawan: %s\n", karyawan1.Kontak.Email)
	fmt.Println()

	fmt.Println("--- 2. Contoh Embedded Struct ---")
	// Membuat instance dari Manajer
	manajer1 := Manajer{
		Orang: Orang{
			Nama: "Siti",
			Umur: 35,
		},
		Posisi:     "Engineering Manager",
		Departemen: "Teknologi",
	}

	// Kita bisa mengakses field dari 'Orang' (Nama, Umur) secara langsung dari 'manajer1'.
	// Seolah-olah field tersebut milik Manajer.
	fmt.Printf("Nama Manajer: %s\n", manajer1.Nama)
	fmt.Printf("Umur Manajer: %d\n", manajer1.Umur)
	fmt.Printf("Posisi Manajer: %s\n", manajer1.Posisi)

	// Method dari struct yang di-embed juga "naik" dan bisa dipanggil langsung.
	manajer1.Sapa()

}
