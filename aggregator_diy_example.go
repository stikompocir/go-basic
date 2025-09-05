package main

import (
	"errors"
	"fmt"
	"strings"
)

// 1. Definisikan tipe MultiError sebagai slice dari error.
type MultiError []error

// 2. Implementasikan method Error() agar sesuai dengan interface error.
func (me MultiError) Error() string {
	if len(me) == 0 {
		return ""
	}

	// Gunakan strings.Builder untuk efisiensi saat membangun string.
	var sb strings.Builder
	fmt.Fprintf(&sb, "%d error(s) occurred:\n", len(me))
	for i, err := range me {
		fmt.Fprintf(&sb, "  - error %d: %s\n", i+1, err.Error())
	}
	return sb.String()
}

// 3. (Opsional tapi direkomendasikan) Buat fungsi pembantu.
func (me MultiError) Append(err error) MultiError {
	if err != nil {
		return append(me, err)
	}
	return me
}

// ErrorOrNil mengembalikan nil jika tidak ada error yang ditambahkan.
func (me MultiError) ErrorOrNil() error {
	if len(me) == 0 {
		return nil
	}
	return me
}

// --- Contoh Penggunaan ---

// validateUser memeriksa beberapa field dan mengumpulkan semua error.
func validateUser(username, email, password string) error {
	var errs MultiError

	if username == "" {
		err s = errs.Append(errors.New("username tidak boleh kosong"))
	}
	if !strings.Contains(email, "@") {
		err s = errs.Append(errors.New("format email tidak valid"))
	}
	if len(password) < 8 {
		err s = errs.Append(errors.New("password minimal harus 8 karakter"))
	}

	return errs.ErrorOrNil()
}

func main() {
	fmt.Println("--- Kasus 1: Validasi Gagal ---")
	err := validateUser("", "invalid-email", "123")
	if err != nil {
		// Cetak error yang sudah diagregasi. Method Error() akan dipanggil.
		fmt.Println(err)
	}

	fmt.Println("\n--- Kasus 2: Validasi Sukses ---")
	err = validateUser("john.doe", "john.doe@example.com", "password123")
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("Validasi user berhasil!")
	}
}
