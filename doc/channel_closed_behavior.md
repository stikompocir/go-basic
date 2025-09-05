# Perilaku Channel yang Sudah Ditutup (Closed Channel)

Memahami apa yang terjadi saat berinteraksi dengan channel yang sudah ditutup adalah hal yang krusial untuk menulis program Go yang robust.

### Mengirim ke Channel yang Sudah Ditutup

Jawaban singkat: **Program Anda akan `panic`**.

Ketika sebuah channel ditutup (`close(ch)`), ini adalah sebuah sinyal kontrak bahwa "tidak akan ada lagi nilai yang dikirim ke channel ini." Mencoba mengirim data ke channel yang sudah ditutup melanggar kontrak ini dan dianggap sebagai kesalahan logika yang fatal.

Go memilih untuk langsung menghentikan program dengan `panic` (fail-fast) daripada membiarkannya berjalan dalam kondisi yang tidak terdefinisi.

**Contoh Panic:**
```go
package main

func main() {
	ch := make(chan int)
	close(ch) // Channel ditutup

	// Baris ini akan menyebabkan panic dengan pesan:
	// panic: send on closed channel
	ch <- 1
}
```

---

### Menerima dari Channel yang Sudah Ditutup

Berkebalikan dengan mengirim, menerima dari channel yang sudah ditutup **TIDAK AKAN PANIC**. Perilaku ini justru sangat berguna.

**Aturan Menerima:**
1.  Jika masih ada nilai di dalam buffer channel, Anda akan terus menerima nilai tersebut sampai buffer kosong.
2.  Setelah channel ditutup DAN buffer-nya kosong, setiap operasi menerima akan langsung berhasil (tidak memblokir) dan mengembalikan **nilai nol (zero value)** untuk tipe data channel tersebut (`0` untuk `int`, `""` untuk `string`, `false` untuk `bool`, dll).

#### Solusi: Bentuk `comma, ok`

Untuk membedakan antara nilai nol asli dengan nilai nol karena channel ditutup, gunakan operasi menerima yang mengembalikan dua nilai:

`nilai, ok := <-ch`

-   `nilai`: Nilai yang diterima (atau zero value).
-   `ok`: Sebuah `bool` yang bernilai:
    -   `true` jika `nilai` adalah data asli dari channel.
    -   `false` jika channel sudah ditutup dan kosong.

**Contoh Menerima yang Aman:**

Cara paling idiomatik untuk membaca semua nilai dari sebuah channel sampai habis adalah dengan `for range`.

```go
package main

import "fmt"

func main() {
	ch := make(chan int, 2)
	ch <- 10
	ch <- 20
	close(ch) // Channel ditutup, tapi masih ada nilai di dalamnya

	// 'range' akan berhenti otomatis saat channel ditutup dan kosong.
	fmt.Println("Membaca dengan 'range':")
	for val := range ch {
		fmt.Printf("Menerima: %d\n", val)
	}

	// Jika kita coba membaca lagi secara manual:
	fmt.Println("\nMencoba membaca lagi:")
	val, ok := <-ch
	fmt.Printf("Menerima: %d, OK? %t\n", val, ok) // Output: Menerima: 0, OK? false
}
```

### Tabel Ringkasan

| Aksi | Channel Terbuka | Channel Tertutup |
| :--- | :--- | :--- |
| **Mengirim (`ch <- data`)** | Blokir (jika unbuffered) atau isi buffer. | **PANIC!** |
| **Menerima (`<-ch`)** | Blokir sampai ada pengirim. | **Tidak Panic.** Langsung mengembalikan **zero value** jika buffer kosong. |
| **Menerima (`v, ok := <-ch`)** | `ok` adalah `true`. | `ok` adalah `false` jika buffer kosong. |
| **Menutup (`close(ch)`)** | Menutup channel. | **PANIC!** (menutup channel yang sudah ditutup) |
```
