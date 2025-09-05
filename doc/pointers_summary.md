# Ringkasan Materi Pointer di Go

Dokumen ini merangkum pembahasan mengenai pointer di Go, mulai dari konsep dasar, kasus penggunaan, hingga topik lanjutan seperti pointer ke pointer.

## 1. Apa itu Pointer?

**Pointer** adalah sebuah variabel yang isinya adalah **alamat memori** dari variabel lain.

- **Analogi:** Jika variabel adalah sebuah **rumah**, maka nilai variabel adalah **isi rumah** tersebut, dan pointer adalah **alamat rumah** itu.

### Operator Kunci
1.  **`&` (Address Of):** Mengembalikan alamat memori dari sebuah variabel. (`&x` → "alamat dari x").
2.  **`*` (Dereferencing):** Mengakses nilai yang ada di sebuah alamat memori yang ditunjuk oleh pointer. (`*p` → "nilai yang ditunjuk oleh p").

### Contoh Dasar
```go
package main

import "fmt"

func main() {
    angka := 100
    
    // ptr menyimpan alamat memori dari 'angka'
    var ptr *int = &angka

    fmt.Printf("Nilai asli 'angka': %d\n", angka)
    fmt.Printf("Alamat 'angka': %p\n", &angka)
    fmt.Printf("Nilai 'ptr' (alamat 'angka'): %p\n", ptr)
    
    // Mengakses nilai 'angka' melalui 'ptr'
    fmt.Printf("Nilai via *ptr: %d\n", *ptr)

    // Mengubah nilai 'angka' melalui 'ptr'
    *ptr = 250
    fmt.Printf("Nilai 'angka' setelah diubah via pointer: %d\n", angka)
}
```

## 2. Pass-by-Value vs. Pass-by-Reference

Ini menjelaskan bagaimana argumen dilewatkan ke sebuah fungsi.

### Pass-by-Value (Default di Go)
- **Konsep:** Fungsi menerima **salinan (copy)** dari nilai argumen.
- **Analogi:** Memberikan **fotokopi** dokumen. Perubahan pada fotokopi tidak akan memengaruhi dokumen asli.
- **Konsekuensi:** Fungsi tidak bisa mengubah variabel asli dari pemanggilnya.

### Pass-by-Reference (Disimulasikan dengan Pointer)
- **Konsep:** Fungsi menerima **alamat memori** dari variabel asli.
- **Analogi:** Memberikan **lokasi/alamat** dokumen asli. Perubahan akan terjadi pada dokumen asli.
- **Konsekuensi:** Fungsi **bisa** mengubah variabel asli dari pemanggilnya.

### Contoh Perbandingan
```go
func ubahByValue(val int) {
    val = 200 // Hanya mengubah salinan
}

func ubahByReference(ptr *int) {
    *ptr = 200 // Mengubah nilai asli
}

func main() {
    x := 10
    ubahByValue(x)
    fmt.Println("Setelah by-value:", x) // Output: 10

    y := 10
    ubahByReference(&y)
    fmt.Println("Setelah by-reference:", y) // Output: 200
}
```

### Catatan Penting untuk Slice, Map, dan Channel
Tipe data ini secara internal sudah mengandung pointer. Jadi, saat dilewatkan ke fungsi, meskipun secara teknis pass-by-value (menyalin header/struct-nya), fungsi tersebut tetap bisa mengubah **isi/elemen** dari slice atau map yang asli.

## 3. Pointer ke Pointer (`**T`)

Ya, Go mendukung pointer ke pointer (dan seterusnya) karena pointer itu sendiri adalah sebuah tipe data.

- `*int`: Pointer ke `int`.
- `**int`: Pointer ke `*int`.

**Analogi:**
- `a` (`int`): Harta Karun.
- `p1` (`*int`): Kertas berisi **lokasi Harta Karun**.
- `p2` (`**int`): Kertas berisi **lokasi kertas pertama**.

### Kasus Penggunaan Utama
Digunakan ketika Anda ingin sebuah fungsi **mengubah arah pointer itu sendiri**, bukan hanya nilai yang ditunjuknya.

```go
package main

import "fmt"

// Fungsi ini bertujuan mengubah pointer `p` di main agar menunjuk ke `b`.
// Untuk itu, ia harus menerima alamat dari `p` itu sendiri (`**int`).
func repoint(pp **int, target *int) {
    *pp = target
}

func main() {
    a := 10
    b := 20

    var p *int = &a
    fmt.Printf("p awalnya menunjuk ke nilai: %d\n", *p)

    // Berikan alamat dari p (&p) agar bisa diubah.
    repoint(&p, &b)

    fmt.Printf("p sekarang menunjuk ke nilai: %d\n", *p)
}
```

## 4. Mengapa Menggunakan Pointer?

1.  **Modifikasi Argumen Fungsi:** Seperti ditunjukkan pada contoh pass-by-reference.
2.  **Efisiensi:** Menghindari penyalinan (copy) data berukuran besar (misal: struct besar). Melewatkan pointer (alamat 8-byte) jauh lebih murah.
3.  **Menandakan Ketiadaan Nilai:** Nilai default (zero value) untuk pointer adalah `nil`. Ini berguna untuk menandakan nilai yang opsional atau tidak ada, yang tidak bisa dilakukan oleh tipe data biasa (misal `struct` kosong vs. `nil`).

```