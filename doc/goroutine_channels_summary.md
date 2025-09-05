
# Ringkasan Materi Goroutine dan Channel di Go

Dokumen ini merangkum pembahasan mendalam tentang Goroutine dan Channel, dua fitur inti yang menjadikan Go bahasa yang kuat untuk pemrograman konkurensi.

## 1. Konsep Dasar

### Goroutine
Goroutine adalah sebuah "thread" yang sangat ringan yang dikelola oleh runtime Go. Biayanya murah untuk dibuat (hanya ~2KB memori stack) dan Go dapat menjalankan ratusan ribu goroutine secara bersamaan.

- **Cara Membuat:** Gunakan keyword `go` di depan sebuah pemanggilan fungsi.
  ```go
  func sayHello() {
      fmt.Println("Hello from Goroutine!")
  }

  func main() {
      go sayHello()
      time.Sleep(1 * time.Second) // Tunggu agar goroutine sempat berjalan
  }
  ```

### Channel
Channel adalah "pipa" yang memiliki tipe data, digunakan untuk berkomunikasi dan sinkronisasi antar goroutine. Ini adalah cara idiomatic di Go untuk berbagi data.

> "Do not communicate by sharing memory; instead, share memory by communicating."

- **Cara Membuat:**
  ```go
  // Unbuffered Channel (sinkron)
  ch1 := make(chan int)

  // Buffered Channel (asinkron, kapasitas 3)
  ch2 := make(chan string, 3)
  ```

- **Operasi Dasar:**
  ```go
  ch <- "data" // Mengirim data ke channel
  nilai := <-ch // Menerima data dari channel
  ```

## 2. Perilaku Blocking Channel

- **Unbuffered Channel:** Pengirim akan **memblokir** (menunggu) sampai ada penerima yang siap, dan sebaliknya. Ini menciptakan titik sinkronisasi yang kuat.
- **Buffered Channel:**
    - Pengirim hanya memblokir jika buffer **penuh**.
    - Penerima hanya memblokir jika buffer **kosong**.

## 3. Channel Searah (Directional Channels)

Fitur ini meningkatkan keamanan tipe dengan membatasi operasi pada sebuah channel, biasanya digunakan pada parameter fungsi.

- **Send-Only:** `chan<- T` (hanya bisa mengirim)
- **Receive-Only:** `<-chan T` (hanya bisa menerima)

```go
// `producer` hanya bisa mengirim ke channel `out`.
func producer(out chan<- string) {
    out <- "Hello"
    close(out)
}

// `consumer` hanya bisa menerima dari channel `in`.
func consumer(in <-chan string) {
    pesan := <-in
    fmt.Println(pesan)
}

func main() {
    ch := make(chan string)
    go producer(ch)
    go consumer(ch)
}
```

## 4. Menangani Channel yang Ditutup

### Aturan Penting
1.  Hanya **pengirim (sender)** yang boleh menutup channel menggunakan `close(ch)`.
2.  Mengirim ke channel yang sudah ditutup akan menyebabkan **`panic`**.
3.  Menerima dari channel yang sudah ditutup **tidak akan memblokir**. Operasi ini akan segera mengembalikan nilai nol (zero value) dari tipe data channel tersebut.

### Cara Memeriksa Channel Tertutup
Gunakan "comma ok" idiom untuk membedakan antara data valid dan nilai nol dari channel yang sudah ditutup.

```go
nilai, ok := <-ch
if !ok {
    // Channel sudah ditutup dan kosong.
    fmt.Println("Channel ditutup.")
} else {
    // `ok` bernilai true, `nilai` adalah data yang valid.
    fmt.Println("Menerima:", nilai)
}
```

Cara paling idiomatic untuk membaca semua data sampai channel ditutup adalah dengan `for range`.

```go
for nilai := range ch {
    // Lakukan sesuatu dengan nilai
}
// Loop akan berhenti otomatis saat channel ditutup dan kosong.
```

## 5. Goroutine Leak

Goroutine leak terjadi ketika sebuah goroutine terblokir selamanya dan tidak pernah bisa selesai. Ini menyebabkan kebocoran memori dan sumber daya.

**Penyebab Umum:**
1.  **Mengirim ke channel yang tidak ada penerimanya.**
2.  **Menerima dari channel yang tidak pernah dikirimi data atau tidak pernah ditutup.**

**Pencegahan:**
- **Pastikan channel ditutup:** Goroutine pengirim harus selalu memanggil `close()` setelah selesai mengirim semua data.
- **Gunakan `context`:** Untuk operasi yang bisa berjalan lama, gunakan `context.Context` untuk memberikan sinyal pembatalan (cancellation) agar goroutine bisa keluar dengan bersih.
- **Gunakan `select` dengan `default`:** Untuk menghindari blokir pada operasi channel.

## 6. Channel vs. Mutex

Keduanya adalah alat untuk menangani konkurensi, tetapi untuk tujuan yang berbeda.

| Kriteria         | Channel                                                              | `sync.Mutex`                                                         |
|------------------|----------------------------------------------------------------------|----------------------------------------------------------------------|
| **Fokus**        | **Komunikasi, Orkestrasi, Serah Terima Data**                        | **Melindungi State/Data Bersama (Shared State)**                     |
| **Analogi**      | Lini perakitan (conveyor belt)                                       | Kamar mandi dengan satu kunci                                        |
| **Kasus Penggunaan** | - Producer-consumer<br>- Worker pools<br>- Signaling (memberi sinyal) | - Melindungi akses ke variabel/struct<br>- Counter<br>- Cache         |
| **Filosofi**     | "Share memory by communicating"                                      | "Communicate by sharing memory"                                      |

### Aturan Praktis
- Gunakan **Channel** ketika Anda perlu **mengatur alur kerja** antar goroutine (misal: "goroutine A harus menunggu hasil dari goroutine B").
- Gunakan **Mutex** ketika Anda perlu **melindungi sebuah data** dari akses bersamaan (misal: "beberapa goroutine ingin mengubah `map` ini pada saat yang sama").
