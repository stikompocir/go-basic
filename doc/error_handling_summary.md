# Ringkasan Error Handling di Go

Dokumen ini merangkum konsep-konsep kunci dan praktik terbaik dalam penanganan error di bahasa pemrograman Go, berdasarkan diskusi kita.

---

## 1. Filosofi Dasar Error di Go

Di Go, error bukanlah *exception* seperti di banyak bahasa lain. Sebaliknya, **error adalah nilai (value) biasa**. Ini mendorong developer untuk secara eksplisit memeriksa dan menangani error di setiap titik di mana error dapat terjadi.

*   **Konvensi:** Fungsi yang dapat gagal akan mengembalikan nilai `error` sebagai nilai kembalian terakhirnya.
    ```go
    func LakukanSesuatu() (Hasil, error) {
        // ...
    }
    ```

*   **Pola Dasar:** Pola `if err != nil` adalah cara paling umum dan idiomatik untuk memeriksa error.
    ```go
    hasil, err := LakukanSesuatu()
    if err != nil {
        // Terjadi error, tangani di sini
        log.Println("Terjadi error:", err)
        return // Atau tindakan penanganan lainnya
    }
    // Tidak ada error, lanjutkan menggunakan 'hasil'
    fmt.Println(hasil)
    ```

### Membuat Error Sederhana

*   **`errors.New(pesan string)`**: Untuk membuat error dengan pesan statis.
    ```go
    return errors.New("file tidak ditemukan")
    ```
*   **`fmt.Errorf(format string, a ...interface{})`**: Untuk membuat error dengan pesan yang dinamis atau terformat.
    ```go
    return fmt.Errorf("gagal memproses ID %d: %s", id, detailError)
    ```

---

## 2. Error Wrapping

Error wrapping adalah fitur penting (diperkenalkan di Go 1.13) yang memungkinkan Anda untuk membungkus sebuah error di dalam error lain, mempertahankan rantai penyebab error. Ini sangat membantu untuk debugging.

*   **Sintaks:** Gunakan kata kerja `%w` di `fmt.Errorf`.
    ```go
    data, err := os.ReadFile("nonexistent.txt")
    if err != nil {
        // Membungkus error asli (err) dengan konteks tambahan
        return fmt.Errorf("gagal membaca file konfigurasi: %w", err)
    }
    ```

*   **Memeriksa Error yang Dibungkus:**
    *   **`errors.Is(err, target error)`**: Memeriksa apakah sebuah error dalam rantai error sama dengan `target` error tertentu (misalnya, `os.ErrNotExist`).
        ```go
        if errors.Is(err, os.ErrNotExist) {
            fmt.Println("File tidak ditemukan!")
        }
        ```
    *   **`errors.As(err, target interface{})`**: Memeriksa apakah sebuah error dalam rantai error dapat di-assign ke tipe error kustom tertentu, dan jika ya, mengekstrak nilainya.
        ```go
        type MyCustomError struct { Code int }
        func (e *MyCustomError) Error() string { return fmt.Sprintf("Error kustom: %d", e.Code) }

        var customErr *MyCustomError
        if errors.As(err, &customErr) {
            fmt.Printf("Ini adalah MyCustomError dengan kode: %d\n", customErr.Code)
        }
        ```

---

## 3. Tipe Error Kustom

Membuat tipe error kustom dengan `struct` memungkinkan Anda untuk menyertakan informasi kontekstual yang lebih kaya daripada sekadar string, memungkinkan penanganan error yang lebih cerdas dan terprogram.

*   **Langkah-langkah:**
    1.  **Definisikan Struct:** Buat `struct` yang akan menampung data tambahan.
        ```go
        type OperationError struct {
            Operation string
            Code      int
            Message   string
        }
        ```
    2.  **Implementasikan `Error() string`**: Tambahkan method ini ke `struct` Anda.
        ```go
        func (e *OperationError) Error() string {
            return fmt.Sprintf("operasi '%s' gagal dengan kode %d: %s", e.Operation, e.Code, e.Message)
        }
        ```
    3.  **Gunakan dan Periksa:** Kembalikan instance dari error kustom Anda, dan gunakan `errors.As()` untuk memeriksanya.
        ```go
        func getUser(id int) (string, error) {
            if id == 0 {
                return "", &OperationError{Operation: "getUser", Code: 404, Message: "user not found"}
            }
            return "John Doe", nil
        }

        // Di pemanggil:
        user, err := getUser(0)
        if err != nil {
            var opErr *OperationError
            if errors.As(err, &opErr) {
                fmt.Printf("Error operasional: %s (Kode: %d)\n", opErr.Message, opErr.Code)
            } else {
                fmt.Printf("Error tidak dikenal: %v\n", err)
            }
        }
        ```

---

## 4. Recoverable vs. Fatal Errors

Membedakan kedua jenis error ini penting untuk desain aplikasi yang tangguh.

*   **Recoverable Errors (Dapat Dipulihkan):**
    *   **Sifat:** Diharapkan, sementara, terisolasi, dapat ditindaklanjuti. Aplikasi bisa melanjutkan dengan aman.
    *   **Contoh:** Input pengguna tidak valid, timeout jaringan, file tidak ditemukan (jika aplikasi bisa meminta path baru).
    *   **Penanganan di Go:** Gunakan pengembalian `error` standar (`if err != nil`). Aplikasi dapat mencoba lagi, memberi tahu pengguna, atau mengambil jalur alternatif.
    *   ```go
        // Contoh: Retry untuk error jaringan
        func fetchData(url string) ([]byte, error) {
            resp, err := http.Get(url)
            if err != nil {
                // Ini recoverable, bisa dicoba lagi atau dilaporkan ke pengguna
                return nil, fmt.Errorf("gagal mengambil data: %w", err)
            }
            // ...
            return nil, nil
        }
        ```

*   **Fatal Errors (Fatal):**
    *   **Sifat:** Tak terduga, merusak, menempatkan aplikasi dalam keadaan tidak konsisten. Aplikasi tidak bisa melanjutkan dengan aman.
    *   **Contoh:** Gagal terhubung ke database saat startup, file konfigurasi utama hilang, `panic` (menunjukkan bug).
    *   **Penanganan di Go:**
        *   **Saat Startup (di `main()`):** Gunakan `log.Fatalf`. Ini akan mencetak pesan error dan kemudian menghentikan program dengan `os.Exit(1)`.
            ```go
            func main() {
                db, err := sql.Open("postgres", "...")
                if err != nil {
                    log.Fatalf("FATAL: Gagal terhubung ke database: %v", err) // Aplikasi berhenti
                }
                // ...
            }
            ```
        *   **Saat Runtime (untuk Bug/Kondisi Sangat Luar Biasa):** Gunakan `panic`. `panic` harus digunakan sangat jarang di kode aplikasi yang stabil, biasanya untuk menunjukkan *bug* yang tidak dapat dipulihkan atau pelanggaran invariant program. `panic` akan menghentikan goroutine saat ini dan, jika tidak di-recover, akan menghentikan seluruh program.
            ```go
            func processCriticalData(data []byte) {
                if data == nil {
                    panic("data kritis tidak boleh nil") // Ini adalah bug programmer
                }
                // ...
            }
            ```

*   **Pentingnya Konteks:** Error yang sama bisa *recoverable* di satu konteks dan *fatal* di konteks lain. Contoh: Gagal koneksi DB saat startup (fatal) vs. gagal koneksi DB untuk satu permintaan HTTP (recoverable untuk server secara keseluruhan).

---

## 5. Error Aggregation (Menggabungkan Banyak Error)

Ketika beberapa operasi dapat gagal secara independen (misalnya, validasi banyak field, operasi konkurensi), Anda mungkin ingin mengumpulkan semua error dan melaporkannya sebagai satu kesatuan.

*   **Pendekatan DIY (`MultiError`):**
    Anda dapat membuat tipe kustom yang menampung slice error dan mengimplementasikan method `Error() string` untuk menggabungkannya.
    ```go
    type MultiError []error

    func (me MultiError) Error() string {
        if len(me) == 0 { return "" }
        var sb strings.Builder
        fmt.Fprintf(&sb, "%d error(s) occurred:\n", len(me))
        for i, err := range me {
            fmt.Fprintf(&sb, "  - error %d: %s\n", i+1, err.Error())
        }
        return sb.String()
    }

    // Contoh penggunaan:
    var allErrs MultiError
    if err1 := validateField1(); err1 != nil { allErrs = append(allErrs, err1) }
    if err2 := validateField2(); err2 != nil { allErrs = append(allErrs, err2) }
    // ...
    if len(allErrs) > 0 { return allErrs }
    return nil
    ```

*   **Menggunakan `errors.Join` (Go 1.20+):**
    Ini adalah cara yang direkomendasikan dan paling sederhana untuk menggabungkan error di Go 1.20 ke atas. `errors.Join` mengembalikan satu error yang membungkus semua error yang diberikan.
    ```go
    // Contoh penggunaan:
    err1 := validateField1()
    err2 := validateField2()
    err3 := validateField3()

    // errors.Join akan mengabaikan error nil
    combinedErr := errors.Join(err1, err2, err3)

    if combinedErr != nil {
        fmt.Println("Beberapa error terjadi:", combinedErr)
        // Anda masih bisa menggunakan errors.Is atau errors.As pada combinedErr
    }
    ```

*   **Rekomendasi:**
    *   Untuk Go 1.20+, selalu gunakan **`errors.Join`**. Ini adalah solusi standar, sederhana, dan efisien.
    *   Jika Anda bekerja dengan versi Go yang lebih lama atau membutuhkan fungsionalitas agregasi yang sangat spesifik (misalnya, error code unik untuk setiap kombinasi error), pendekatan DIY masih relevan.
    *   Untuk proyek yang lebih besar, library pihak ketiga seperti `go.uber.org/multierr` juga menyediakan fitur agregasi error yang canggih.

---

Semoga ringkasan ini membantu Anda memahami dan menerapkan penanganan error yang efektif di Go!

