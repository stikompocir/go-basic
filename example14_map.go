package main

import "fmt"

func main() {
	// --- 1. Membuat dan Menginisialisasi Map ---

	// Cara terbaik untuk membuat map adalah dengan fungsi `make`.
	// map[string]int artinya: kunci bertipe string, nilai bertipe int.
	populasi := make(map[string]int)

	// Menambahkan atau mengubah elemen
	populasi["Jakarta"] = 10
	populasi["Bandung"] = 2
	populasi["Surabaya"] = 3

	fmt.Println("Map populasi:", populasi)
	fmt.Println("Populasi Bandung:", populasi["Bandung"])

	// Cara lain: inisialisasi langsung dengan map literal
	ibukota := map[string]string{
		"Indonesia": "Jakarta",
		"Jepang":    "Tokyo",
		"Prancis":   "Paris", // Koma di akhir itu wajib jika kurung tutup di baris baru
	}
	fmt.Println("\nMap ibukota:", ibukota)

	// --- 2. Mengambil Nilai dan Mengecek Keberadaan Kunci ---

	// Mengambil nilai dari kunci yang tidak ada akan menghasilkan nilai nol (zero value)
	// untuk tipe data nilai tersebut (string -> "", int -> 0).
	fmt.Printf("Ibukota Jerman: '%s'\n", ibukota["Jerman"]) // Akan mencetak string kosong ''

	// Ini bisa jadi masalah. Bagaimana membedakan antara nilai yang memang kosong
	// dengan kunci yang tidak ada? Gunakan "comma ok" idiom.

	// "comma ok" idiom
	// Jika kunci "Jerman" ada, `ok` akan menjadi `true` dan `val` berisi nilainya.
	// Jika tidak ada, `ok` akan menjadi `false` dan `val` berisi nilai nol.
	val, ok := ibukota["Jerman"]
	if ok {
		fmt.Println("Ibukota Jerman adalah", val)
	} else {
		fmt.Println("Data ibukota Jerman tidak ditemukan.")
	}

	// --- 3. Menghapus Elemen ---
	fmt.Println("\nMap ibukota sebelum dihapus:", ibukota)
	delete(ibukota, "Prancis")
	fmt.Println("Map ibukota setelah 'Prancis' dihapus:", ibukota)

	// --- 4. Iterasi Menggunakan for...range ---
	fmt.Println("\nIterasi map populasi:")
	// Perhatikan: urutannya tidak dijamin!
	for kota, jumlah := range populasi {
		fmt.Printf("- Populasi di %s adalah %d juta jiwa.\n", kota, jumlah)
	}

	// --- 5. Panjang Map ---
	fmt.Println("\nJumlah data di map populasi:", len(populasi))
}
