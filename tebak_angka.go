
package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	// Membuat generator angka acak baru yang di-seed dengan waktu saat ini.
	// Ini memastikan kita mendapatkan angka yang berbeda setiap kali menjalankan program.
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	secretNumber := r.Intn(100) + 1 // Angka acak antara 1 dan 100

	fmt.Println("=======================")
	fmt.Println("   Game Tebak Angka    ")
	fmt.Println("=======================")
	fmt.Println("Saya telah memilih sebuah angka antara 1 dan 100.")
	fmt.Println("Coba tebak angka tersebut!")
	fmt.Println("-----------------------")

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("Masukkan tebakan Anda: ")

		// Membaca input dari pengguna
		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Gagal membaca input. Silakan coba lagi.")
			continue
		}

		// Menghapus karakter newline dari input
		input = strings.TrimSpace(input)

		// Mengonversi input string ke integer
		guess, err := strconv.Atoi(input)
		if err != nil {
			fmt.Println("Input tidak valid. Harap masukkan angka.")
			continue
		}

		// Membandingkan tebakan dengan angka rahasia
		if guess < secretNumber {
			fmt.Println("Tebakan Anda terlalu rendah!")
		} else if guess > secretNumber {
			fmt.Println("Tebakan Anda terlalu tinggi!")
		} else {
			fmt.Println("=============================================")
			fmt.Printf("Selamat! Anda berhasil menebak angkanya: %d\n", secretNumber)
			fmt.Println("=============================================")
			break // Keluar dari loop jika tebakan benar
		}
	}
}
