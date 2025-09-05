package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	// 1. Validasi argumen dari command line
	if len(os.Args) != 4 {
		fmt.Fprintf(os.Stderr, "Penggunaan: %s <file_path> <key> <value>\n", os.Args[0])
		os.Exit(1)
	}

	filePath := os.Args[1]
	key := os.Args[2]
	newValue := os.Args[3]

	// 2. Baca konten file .env
	// os.ReadFile menangani pembukaan dan penutupan file secara otomatis.
	content, err := os.ReadFile(filePath)
	if err != nil {
		// Jika file tidak ada, kita anggap saja kontennya kosong.
		// Program akan membuat file baru nanti.
		if !os.IsNotExist(err) {
			log.Fatalf("Gagal membaca file %s: %v", filePath, err)
		}
	}

	// 3. Proses baris per baris untuk mencari dan mengganti key
	lines := strings.Split(string(content), "\n")
	keyFound := false
	prefix := key + "="

	for i, line := range lines {
		if strings.HasPrefix(line, prefix) {
			// Jika key ditemukan, ganti baris ini dengan nilai yang baru.
			lines[i] = prefix + newValue
			keyFound = true
			break // Hentikan loop setelah key ditemukan
		}
	}

	// 4. Jika key tidak ditemukan, tambahkan di akhir
	if !keyFound {
		// Pastikan tidak ada baris kosong di akhir sebelum menambahkan
		if len(lines) > 0 && lines[len(lines)-1] == "" {
			lines[len(lines)-1] = prefix + newValue
		} else {
			lines = append(lines, prefix+newValue)
		}
	}

	// 5. Tulis kembali konten yang sudah dimodifikasi ke file
	output := strings.Join(lines, "\n")
	err = os.WriteFile(filePath, []byte(output), 0644)
	if err != nil {
		log.Fatalf("Gagal menulis ke file %s: %v", filePath, err)
	}

	fmt.Printf("Berhasil memperbarui/menambahkan key '%s' di file %s\n", key, filePath)
}
