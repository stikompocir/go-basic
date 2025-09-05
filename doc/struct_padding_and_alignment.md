# Bagaimana Urutan Field Mempengaruhi Ukuran Memori Struct (Padding & Alignment)

Urutan field dalam sebuah struct di Go sangat mempengaruhi total ukuran memori yang digunakannya. Ini disebabkan oleh mekanisme level rendah yang disebut **memory alignment** dan **padding**.

### Analogi: Menyusun Barang di Rak (Tetris)

Bayangkan rak buku dengan baris-baris yang masing-masing memiliki 8 slot. Anda punya:
- 1 **buku besar** (8 slot)
- 2 **buku kecil** (masing-masing 1 slot)

Aturan: **Buku besar harus selalu dimulai dari awal baris.**

- **Cara Tidak Efisien:** Meletakkan 1 buku kecil di baris pertama, lalu buku besar di baris kedua (karena tidak muat di baris pertama), dan buku kecil terakhir di baris ketiga. Ini memakan **3 baris (24 slot)**.
- **Cara Efisien:** Meletakkan buku besar di baris pertama, lalu 2 buku kecil di baris kedua. Ini hanya memakan **2 baris (16 slot)**.

Go melakukan hal yang sama dengan memori.

---


### Konsep Kunci: Alignment & Padding

1.  **Alignment (Penyelarasan)**: Syarat bagi sebuah tipe data untuk berada di alamat memori yang merupakan kelipatan dari ukurannya. Ini memungkinkan CPU untuk mengakses data dengan sangat cepat.
    - `int64` (8 byte) ingin berada di alamat kelipatan 8.
    - `int32` (4 byte) ingin berada di alamat kelipatan 4.
    - `bool`, `byte` (1 byte) tidak punya syarat khusus.

2.  **Padding (Bantalan)**: Untuk memenuhi syarat alignment, Go compiler akan menyisipkan byte kosong (padding) di antara field. Ini adalah "slot kosong" yang terbuang.

Sebuah `struct` juga memiliki alignment, yang ditentukan oleh alignment field terbesarnya. Ukuran total struct harus merupakan kelipatan dari alignment-nya.

### Contoh Praktis (Sistem 64-bit)

#### Struct 1: Urutan Tidak Optimal

```go
type BadStruct struct {
	FieldA bool   // 1 byte
	FieldB int64  // 8 bytes
	FieldC bool   // 1 byte
}
```

**Layout Memori:**
```
| Byte 0 | Byte 1-7                     | Byte 8-15 | Byte 16 | Byte 17-23                   |
|--------|------------------------------|-----------|---------|------------------------------|
| FieldA | PADDING (7 bytes)            | FieldB    | FieldC  | PADDING (7 bytes)            |
| (1 byte) | (agar FieldB mulai di kelipatan 8) | (8 bytes) | (1 byte)| (agar total size kelipatan 8) |
```

- `FieldA` (1 byte) di byte 0.
- **7 byte padding** ditambahkan agar `FieldB` bisa mulai di byte 8 (kelipatan 8).
- `FieldB` (8 bytes) dari byte 8-15.
- `FieldC` (1 byte) di byte 16.
- Total saat ini: 1+7+8+1 = 17 byte. Alignment struct adalah 8, jadi ukuran total harus kelipatan 8. Kelipatan 8 berikutnya adalah 24. Maka, ditambahkan **7 byte padding** lagi.
- **Total Ukuran di Memori: 24 Bytes**

#### Struct 2: Urutan Optimal

Urutkan field dari terbesar ke terkecil.

```go
type GoodStruct struct {
	FieldB int64  // 8 bytes
	FieldA bool   // 1 byte
	FieldC bool   // 1 byte
}
```

**Layout Memori:**
```
| Byte 0-7  | Byte 8 | Byte 9 | Byte 10-15                  |
|-----------|--------|--------|-----------------------------|
| FieldB    | FieldA | FieldC | PADDING (6 bytes)           |
| (8 bytes) | (1 byte) | (1 byte) | (agar total size kelipatan 8) |
```

- `FieldB` (8 bytes) dari byte 0-7.
- `FieldA` (1 byte) di byte 8.
- `FieldC` (1 byte) di byte 9.
- Total saat ini: 8+1+1 = 10 byte. Alignment struct adalah 8. Ukuran total harus kelipatan 8. Kelipatan 8 berikutnya adalah 16. Maka, ditambahkan **6 byte padding**.
- **Total Ukuran di Memori: 16 Bytes**

### Hasil

Hanya dengan mengubah urutan field, kita menghemat **8 bytes** per struct (33% lebih efisien). Ini sangat signifikan jika Anda membuat jutaan instance dari struct ini.

### Aturan Praktis (Rule of Thumb)

> Untuk mengoptimalkan ukuran struct, **urutkan field dari tipe data terbesar ke tipe data terkecil.**

Anda bisa memverifikasi ini dengan kode:

```go
package main

import (
	"fmt"
	"unsafe"
)

type BadStruct struct {
	FieldA bool
	FieldB int64
	FieldC bool
}

type GoodStruct struct {
	FieldB int64
	FieldA bool
	FieldC bool
}

func main() {
	fmt.Printf("Ukuran BadStruct : %d bytes\n", unsafe.Sizeof(BadStruct{}))
	fmt.Printf("Ukuran GoodStruct: %d bytes\n", unsafe.Sizeof(GoodStruct{}))
}
```

```