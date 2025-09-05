
package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

// Skenario: Membaca nama admin dari sebuah file konfigurasi.
// File berisi satu baris: "admin = nama_admin"
func getAdminName(filePath string) (string, error) {
	// 1. Skenario WRAP: Kegagalan disebabkan oleh error dari panggilan lain.
	data, err := os.ReadFile(filePath)
	if err != nil {
		// Gagal membaca nama admin KARENA file tidak bisa dibaca.
		// Kita bungkus error dari os.ReadFile untuk mempertahankan penyebab aslinya.
		return "", fmt.Errorf("gagal membuka file konfigurasi: %w", err)
	}

	content := string(data)
	parts := strings.Split(content, "=")

	// 2. Skenario NEW: Kegagalan disebabkan oleh logika di level ini.
	if len(parts) != 2 || strings.TrimSpace(parts[0]) != "admin" {
		// Format file salah. Ini adalah error validasi di level kita.
		// Tidak ada error lain untuk dibungkus. Kita buat yang baru.
		return "", errors.New("format file konfigurasi tidak valid, harus 'admin = nama'")
	}

	adminName := strings.TrimSpace(parts[1])

	// 3. Skenario NEW (lagi): Validasi logika bisnis.
	if adminName == "" {
		return "", errors.New("nama admin tidak boleh kosong di file konfigurasi")
	}

	return adminName, nil
}

func main() {
	// Coba panggil dengan file yang tidak ada (akan memicu WRAP)
	_, err := getAdminName("config.txt")
	if err != nil {
		fmt.Printf("Error 1: %s", err)
		// Kita bisa memeriksa penyebab aslinya!
		if errors.Is(err, os.ErrNotExist) {
			fmt.Println("  --> Penyebabnya adalah file tidak ditemukan (os.ErrNotExist).")
		}
	}

	// Buat file dengan format salah (akan memicu NEW)
	os.WriteFile("bad_config.txt", []byte("user = john"), 0644)
	_, err = getAdminName("bad_config.txt")
	if err != nil {
		fmt.Printf("Error 2: %s", err)
	}
	os.Remove("bad_config.txt")
}
