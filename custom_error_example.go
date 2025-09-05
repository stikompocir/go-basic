
package main

import (
	"errors"
	"fmt"
	"time"
)

// 1. Definisikan Struct untuk error kustom kita
type OperationError struct {
	Operation string
	Code      int
	Message   string
	Timestamp time.Time
}

// 2. Implementasikan method Error() string agar sesuai dengan interface 'error'
func (e *OperationError) Error() string {
	return fmt.Sprintf("operasi '%s' gagal dengan kode %d: %s", e.Operation, e.Code, e.Message)
}

// 3. Gunakan di dalam fungsi yang bisa gagal
func getUser(id int) (string, error) {
	if id == 0 {
		// Kembalikan instance dari error kustom kita
		return "", &OperationError{
			Operation: "getUser",
			Code:      404,
			Message:   "user not found",
			Timestamp: time.Now(),
		}
	}
	// Sukses
	return "John Doe", nil
}

func main() {
	// Panggil fungsi
	user, err := getUser(0)

	if err != nil {
		fmt.Println("Terjadi error...")

		var opErr *OperationError
		// 4. Gunakan errors.As() untuk memeriksa apakah 'err' adalah tipe OperationError
		//    dan untuk mengekstrak nilainya ke dalam opErr.
		if errors.As(err, &opErr) {
			fmt.Println("Ini adalah error operasional yang bisa kita tangani:")
			fmt.Printf("  - Operasi: %s
", opErr.Operation)
			fmt.Printf("  - Kode   : %d
", opErr.Code)
			fmt.Printf("  - Pesan  : %s
", opErr.Message)
			fmt.Printf("  - Waktu  : %s
", opErr.Timestamp.Format(time.RFC3339))
			// Di sini kita bisa membuat keputusan berdasarkan opErr.Code
			// misalnya, jika opErr.Code == 500, coba lagi.
		} else {
			fmt.Printf("Ini adalah error tipe lain yang tidak terduga: %v
", err)
		}
	} else {
		fmt.Printf("User ditemukan: %s
", user)
	}
}
