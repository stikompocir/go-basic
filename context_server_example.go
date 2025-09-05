
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"
)

// slowOperation adalah fungsi yang mensimulasikan pekerjaan berat.
// Fungsi ini mendengarkan sinyal pembatalan dari `ctx`.
func slowOperation(ctx context.Context) (string, error) {
	fmt.Println("Memulai operasi berat...")

	// Kita menggunakan `select` untuk menunggu salah satu dari dua kejadian:
	// 1. Pekerjaan selesai (setelah 3 detik).
	// 2. Konteks dibatalkan (`ctx.Done()`)
	select {
	case <-time.After(3 * time.Second): // Simulasi pekerjaan yang lebih lama dari timeout
		fmt.Println("Operasi berat selesai.")
		return "Hasil dari operasi berat", nil

	case <-ctx.Done(): // Sinyal pembatalan diterima
		// ctx.Err() akan memberi tahu kita mengapa konteks dibatalkan.
		err := ctx.Err()
		log.Printf("Operasi dibatalkan: %v\n", err)
		return "", err
	}
}

// httpHandler adalah handler untuk request HTTP.
func httpHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("Request diterima.")

	// Dapatkan konteks dari request yang masuk. Server HTTP Go secara otomatis
	// mengelola pembatalan jika klien menutup koneksi.
	baseCtx := r.Context()

	// Buat konteks turunan dengan timeout 2 detik.
	// Ini berarti kita memberi `slowOperation` waktu maksimal 2 detik.
	ctx, cancel := context.WithTimeout(baseCtx, 2*time.Second)
	defer cancel() // Pastikan cancel dipanggil untuk membersihkan resource.

	// Panggil operasi berat dengan konteks yang memiliki timeout.
	result, err := slowOperation(ctx)

	if err != nil {
		// Jika ada error (misalnya, timeout), kirim pesan error.
		// http.Error akan secara otomatis mengatur status code yang sesuai.
		if err == context.DeadlineExceeded {
			http.Error(w, "Request timeout", http.StatusGatewayTimeout)
		} else {
			http.Error(w, "Request dibatalkan oleh klien", http.StatusRequestTimeout) // 499, non-standard
		}
		return
	}

	// Jika berhasil, kirim hasilnya.
	fmt.Fprintf(w, "Hasil: %s\n", result)
	log.Println("Request berhasil diproses.")
}

func main() {
	http.HandleFunc("/", httpHandler)

	fmt.Println("Server berjalan di http://localhost:8080")
	fmt.Println("Coba akses http://localhost:8080 di browser Anda.")
	fmt.Println("Request akan timeout karena operasi (3 detik) > timeout (2 detik).")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
