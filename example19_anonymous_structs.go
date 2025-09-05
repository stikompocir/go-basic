package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	fmt.Println("---")

	// Mendefinisikan dan menginisialisasi anonymous struct secara langsung.
	// Perhatikan bagaimana `struct { ... }` langsung menjadi tipe dari variabel `mahasiswa`.
	mahasiswa := struct {
		Nama   string
		NIM    string
		Status string
	}{
		Nama:   "Dewi",
		NIM:    "123456",
		Status: "Aktif",
	}

	fmt.Printf("Data Mahasiswa: %+v\n", mahasiswa)
	fmt.Printf("Nama: %s, Status: %s\n", mahasiswa.Nama, mahasiswa.Status)
	fmt.Println()

	fmt.Println("---")

	// Misalkan kita menerima data JSON yang kompleks seperti ini dari sebuah API.
	jsonString := `{ 
        "id": "prod-101",
        "namaProduk": "Laptop Super Canggih",
        "harga": 15000000,
        "stok": 25,
        "supplier": {
            "id": "sup-007",
            "nama": "PT. Teknologi Jaya",
            "alamat": "Jl. Industri No. 42"
        },
        "tags": ["elektronik", "komputer", "laptop"]
    }`

	// Kita hanya butuh nama produk dan harganya. 
	// Membuat struct bernama untuk ini akan berlebihan.
	// Jadi, kita gunakan anonymous struct untuk menampung data yang akan di-unmarshal.
	var produkParsial struct {
		Nama  string `json:"namaProduk"` // Gunakan struct tag untuk mencocokkan nama field JSON
		Harga int    `json:"harga"`
	}

	// Unmarshal data JSON ke dalam anonymous struct kita.
	// json.Unmarshal butuh pointer, jadi kita berikan alamat memori dari `produkParsial`.
	// Kita abaikan error untuk contoh ini dengan menggunakan blank identifier `_`.
	_ = json.Unmarshal([]byte(jsonString), &produkParsial)

	fmt.Println("Kita berhasil mem-parsing sebagian data JSON tanpa membuat struct bernama.")
	fmt.Printf("Nama Produk: %s\n", produkParsial.Nama)
	fmt.Printf("Harga: Rp %d\n", produkParsial.Harga)

}
