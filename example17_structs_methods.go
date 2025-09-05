package main

import (
	"fmt"
	"math"
)

// --- Definisi Interface ---
// Interface 'Bentuk' mendefinisikan sebuah "kontrak".
// Tipe apa pun yang memiliki method `HitungLuas() float64` dan `Keliling() float64`
// secara otomatis dianggap sebagai tipe 'Bentuk'.
type Bentuk interface {
	HitungLuas() float64
	Keliling() float64
}

// --- Tipe Struct Pertama: PersegiPanjang ---
type PersegiPanjang struct {
	Panjang float64
	Lebar   float64
}

// Method untuk PersegiPanjang yang memenuhi kontrak 'Bentuk'
func (pp PersegiPanjang) HitungLuas() float64 {
	return pp.Panjang * pp.Lebar
}

func (pp PersegiPanjang) Keliling() float64 {
	return 2*pp.Panjang + 2*pp.Lebar
}

// --- Tipe Struct Kedua: Lingkaran ---
type Lingkaran struct {
	Radius float64
}

// Method untuk Lingkaran yang juga memenuhi kontrak 'Bentuk'
func (l Lingkaran) HitungLuas() float64 {
	return math.Pi * l.Radius * l.Radius
}

func (l Lingkaran) Keliling() float64 {
	return 2 * math.Pi * l.Radius
}

// --- Fungsi yang Menggunakan Interface ---
// Fungsi ini dapat menerima BENTUK apa pun (PersegiPanjang, Lingkaran, dll)
// selama tipe tersebut memenuhi kontrak interface 'Bentuk'.
// Ini membuat fungsi kita sangat fleksibel dan dapat digunakan kembali.
func CetakInfoBentuk(b Bentuk) {
	// Menggunakan fmt.Printf untuk menampilkan tipe dari 'b'
	fmt.Printf("--- Info untuk %T ---\n", b)
	fmt.Printf("Luas\t\t: %.2f\n", b.HitungLuas())
	fmt.Printf("Keliling\t: %.2f\n", b.Keliling())
	fmt.Println()
}

func main() {
	// Membuat instance (objek) dari struct kita
	persegi := PersegiPanjang{Panjang: 10, Lebar: 5}
	lingkaran := Lingkaran{Radius: 7}

	// Memanggil fungsi CetakInfoBentuk dengan tipe yang berbeda-beda.
	// Keduanya valid karena keduanya memenuhi interface 'Bentuk'.
	CetakInfoBentuk(persegi)
	CetakInfoBentuk(lingkaran)

}
