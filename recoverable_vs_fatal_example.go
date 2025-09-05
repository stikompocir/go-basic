
package main

import (
	"errors"
	"fmt"
	"log"
	"math/rand"
	"time"
)

// --- Representasi Database Palsu ---
var dbConnected bool

// connectToDatabase mensimulasikan koneksi ke DB saat startup.
// Bisa gagal secara acak.
func connectToDatabase() error {
	if rand.Intn(2) == 0 { // 50% kemungkinan gagal
		return errors.New("jaringan ke server database terputus")
	}
	dbConnected = true
	log.Println("Koneksi database berhasil.")
	return nil
}

// queryUser mensimulasikan query untuk satu permintaan.
// Bisa gagal secara acak jika DB sudah terkoneksi.
func queryUser(userID int) (string, error) {
	if !dbConnected {
		// Ini adalah bug, seharusnya tidak pernah terjadi jika startup berhasil.
		// Kandidat untuk panic.
		panic("query dipanggil sebelum database terkoneksi")
	}
	if rand.Intn(4) == 0 { // 25% kemungkinan query gagal
		return "", errors.New("query timeout")
	}
	return fmt.Sprintf("User-%d", userID), nil
}

// --- Logika Aplikasi ---

// handleRequest mensimulasikan penanganan satu permintaan masuk.
func handleRequest(userID int) {
	log.Printf("--- Menangani permintaan untuk user %d ---", userID)

	// Memanggil fungsi yang bisa menghasilkan RECOVERABLE error.
	user, err := queryUser(userID)
	if err != nil {
		// Ini RECOVERABLE. Kita hanya log error untuk permintaan ini
		// dan melanjutkan tanpa menghentikan seluruh aplikasi.
		log.Printf("RECOVERABLE: Gagal memproses user %d: %v", userID, err)
		return // Hentikan penanganan untuk permintaan ini saja.
	}

	log.Printf("Berhasil mendapatkan data: %s", user)
}

func main() {
	rand.Seed(time.Now().UnixNano())

	// Memanggil fungsi yang bisa menghasilkan FATAL error saat startup.
	err := connectToDatabase()
	if err != nil {
		// Ini FATAL. Aplikasi tidak bisa berjalan tanpa database.
		// Gunakan log.Fatalf untuk log dan exit.
		log.Fatalf("FATAL: Tidak bisa melanjutkan startup: %v", err)
	}

	// Jika startup berhasil, aplikasi mulai berjalan dan melayani permintaan.
	log.Println("Aplikasi berjalan, mulai melayani permintaan...")
	for i := 1; i <= 5; i++ {
		handleRequest(i)
		time.Sleep(500 * time.Millisecond)
	}
	log.Println("Selesai.")
}
