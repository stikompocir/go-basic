package main

import (
	"fmt"
	"os"
	"time"
)

func main() {
	// Memastikan pengguna memberikan argumen tanggal lahir
	if len(os.Args) < 2 {
		fmt.Println("Penggunaan: go run example01_advanced_age.go DD-MM-YYYY")
		return
	}

	// Mengambil input tanggal lahir dari argumen
	inputTanggalLahir := os.Args[1]

	// Go menggunakan layout spesifik untuk mem-parsing waktu. Ini adalah cara Go.
	// 02 untuk hari, 01 untuk bulan, 2006 untuk tahun.
	layout := "02-01-2006"
	tanggalLahir, err := time.Parse(layout, inputTanggalLahir)

	// Penanganan error jika format tanggal salah
	if err != nil {
		fmt.Println("Error: Format tanggal tidak valid. Gunakan format DD-MM-YYYY.")
		fmt.Println("Detail error:", err)
		return
	}

	// Menghitung umur
	hariIni := time.Now()
	umur := hariIni.Year() - tanggalLahir.Year()

	// Menyesuaikan umur jika ulang tahun untuk tahun ini belum terjadi
	// Cek apakah bulan ini sebelum bulan lahir, atau
	// bulannya sama tapi hari ini sebelum hari lahir.
	if hariIni.Month() < tanggalLahir.Month() || (hariIni.Month() == tanggalLahir.Month() && hariIni.Day() < tanggalLahir.Day()) {
		umur-- // Kurangi umur 1 tahun
	}

	fmt.Printf("Tanggal Lahir: %s\n", tanggalLahir.Format("02 January 2006"))
	fmt.Printf("Umur Anda saat ini adalah %d tahun.\n", umur)

	// Logika if-else berdasarkan umur yang sudah dihitung
	if umur >= 17 {
		fmt.Println("Status: Anda sudah bisa melakukan perekaman E-KTP.")
	} else {
		fmt.Printf("Status: Anda baru bisa melakukan perekaman E-KTP dalam %d tahun lagi.\n", 17-umur)
	}
}
