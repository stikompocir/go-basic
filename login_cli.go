package main

import (
	"flag"
	"fmt"
)

func main() {
	// Definisikan flag yang kita harapkan dari pengguna.
	// flag.String mengembalikan pointer ke string (*string), bukan string itu sendiri.
	// Argumen: (nama flag, nilai default, pesan bantuan)
	usernamePtr := flag.String("u", "", "Username untuk login")
	passwordPtr := flag.String("p", "", "Password untuk login")

	// Setelah semua flag didefinisikan, panggil flag.Parse().
	// Ini akan mengisi variabel pointer di atas dengan nilai dari argumen baris perintah.
	flag.Parse()

	// --- Logika Validasi ---
	const usernameBenar string = "admin"
	const passwordBenar string = "s3cr3tP@ssw0rd"

	fmt.Println("Mencoba otentikasi...")

	// Untuk mendapatkan nilai dari pointer, kita gunakan operator dereference (*).
	// Jadi, *usernamePtr memberikan nilai string yang sebenarnya.
	if *usernamePtr == usernameBenar && *passwordPtr == passwordBenar {
		fmt.Println("Status: Login Berhasil!")
	} else {
		fmt.Println("Status: Login Gagal. Username atau password salah.")
	}

	// Catatan: Coba jalankan dengan flag -h untuk melihat pesan bantuan yang kita tulis.
	// go run login_cli.go -h
}
