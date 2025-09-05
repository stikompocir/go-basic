package main

import "fmt"

func main() {
	// Di aplikasi nyata, ini akan datang dari database atau API.
	// Kita menggunakan 'const' karena ini adalah nilai yang tidak seharusnya berubah.
	const usernameBenar string = "admin"
	const passwordBenar string = "s3cr3tP@ssw0rd"

	// Input dari pengguna (kita hardcode untuk contoh ini)
	usernameInput := "admin"
	passwordInput := "password123"

	fmt.Printf("Mencoba login dengan username: '%s' dan password: '%s'\n", usernameInput, passwordInput)

	// Logika if dengan operator && (AND)
	// Kondisi ini hanya akan 'true' jika KEDUA perbandingan bernilai 'true'.
	if usernameInput == usernameBenar && passwordInput == passwordBenar {
		// Blok ini hanya berjalan jika username DAN password cocok.
		fmt.Println("Status: Login Berhasil. Selamat datang!")
	} else {
		// Blok ini berjalan jika salah satu (atau keduanya) tidak cocok.
		fmt.Println("Status: Login Gagal. Username atau password salah.")
	}

	// --- Contoh kedua dengan input yang BENAR untuk menunjukkan hasil sukses ---
	fmt.Println("\n--- Percobaan Kedua ---")
	usernameInput = "admin"
	passwordInput = "s3cr3tP@ssw0rd"
	fmt.Printf("Mencoba login dengan username: '%s' dan password: '%s'\n", usernameInput, passwordInput)
	if usernameInput == usernameBenar && passwordInput == passwordBenar {
		fmt.Println("Status: Login Berhasil. Selamat datang!")
	} else {
		fmt.Println("Status: Login Gagal. Username atau password salah.")
	}
}
