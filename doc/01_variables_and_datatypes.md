# Ringkasan: Variabel dan Tipe Data di Go

Dokumen ini merangkum konsep-konsep dasar tentang variabel dan tipe data dalam bahasa pemrograman Go.

## 1. Deklarasi Variabel

Ada tiga cara utama untuk mendeklarasikan variabel di Go.

### a. Deklarasi Eksplisit
Menyebutkan tipe data secara eksplisit. Baik untuk kejelasan.
```go
var nama string = "Alice"
```

### b. Inferensi Tipe
Go dapat secara otomatis menyimpulkan (infer) tipe data dari nilai yang diberikan.
```go
var umur = 30 // Go tahu ini adalah int
```

### c. Deklarasi Singkat (Short Declaration)
Cara paling umum dan ringkas untuk mendeklarasikan dan menginisialisasi variabel di dalam fungsi. Tidak bisa digunakan di luar fungsi.
```go
aktif := true // Go tahu ini adalah bool
```

---

## 2. Tipe Data

Go adalah bahasa yang diketik secara statis (statically typed), jadi setiap variabel memiliki tipe.

### a. Tipe Data Dasar
Ini adalah tipe yang paling sering digunakan:
- **`string`**: Untuk data teks. Contoh: `"Hello, World!"`
- **`int`**: Untuk bilangan bulat (default). Contoh: `123`, `-45`
- **`float64`**: Untuk bilangan desimal (default). Contoh: `3.14`, `99.9`
- **`bool`**: Untuk nilai kebenaran. Hanya bisa `true` atau `false`.

### b. Tipe Data Numerik Spesifik
Go menyediakan kontrol presisi atas ukuran data.

- **Integers (Signed & Unsigned)**:
  - Signed (bisa negatif): `int8`, `int16`, `int32`, `int64`
  - Unsigned (hanya positif): `uint8`, `uint16`, `uint32`, `uint64`

- **Floating-Point**:
  - `float32`: Presisi tunggal.
  - `float64`: Presisi ganda (lebih akurat, default).

#### Tabel Batasan Ukuran Tipe Data

| Tipe Data | Ukuran         | Jangkauan Nilai                                               |
|-----------|----------------|---------------------------------------------------------------|
| `int8`    | 1 byte (8 bit) | -128 hingga 127                                               |
| `uint8`   | 1 byte (8 bit) | 0 hingga 255                                                  |
| `int16`   | 2 byte (16 bit)| -32,768 hingga 32,767                                         |
| `uint16`  | 2 byte (16 bit)| 0 hingga 65,535                                               |
| `int32`   | 4 byte (32 bit)| -2,147,483,648 hingga 2,147,483,647                           |
| `uint32`  | 4 byte (32 bit)| 0 hingga 4,294,967,295                                        |
| `int64`   | 8 byte (64 bit)| -9,223,372,036,854,775,808 hingga 9,223,372,036,854,775,807   |
| `uint64`  | 8 byte (64 bit)| 0 hingga 18,446,744,073,709,551,615                           |

**Catatan Penting**:
- Tipe `int` dan `uint` memiliki ukuran yang tergantung pada arsitektur sistem (32-bit atau 64-bit) dan paling umum digunakan untuk integer secara umum.
- `byte` adalah alias untuk `uint8`.
- `rune` adalah alias untuk `int32`.

### c. Tipe Alias untuk Karakter
Ini sangat penting untuk memproses teks.

- **`byte`**: Adalah alias untuk `uint8`. Merepresentasikan satu byte data, cocok untuk karakter **ASCII**.
  ```go
  var hurufA byte = 'A' // Nilai aslinya 65
  ```

- **`rune`**: Adalah alias untuk `int32`. Merepresentasikan satu karakter **Unicode**, yang bisa berupa simbol atau karakter dari bahasa apa pun.
  ```go
  var simbol rune = 'Φ' // Karakter Yunani
  ```

---

## 3. Konsep Penting Lainnya

### a. Zero Values (Nilai Nol)

Jika sebuah variabel dideklarasikan tanpa nilai awal, Go akan secara otomatis memberikannya "nilai nol" (zero value). Ini memastikan tidak ada variabel dengan nilai yang tidak terdefinisi.

| Tipe Data | Nilai Nol (Zero Value) |
|-----------|------------------------|
| `int`     | `0`                    |
| `float64` | `0.0`                  |
| `string`  | `""` (string kosong)   |
| `bool`    | `false`                |
| `pointer` | `nil`                  |

```go
var jumlah int
var nama string
fmt.Printf("jumlah: %d, nama: '%s'\n", jumlah, nama)
// Output: jumlah: 0, nama: ''
```

### b. Constants (Konstanta)

Digunakan untuk nilai yang tidak akan pernah berubah. Dideklarasikan dengan `const`.

```go
const Pi = 3.14159
const VersiAplikasi = "1.0.2"
```

### c. Konversi Tipe (Type Conversion)

Go tidak melakukan konversi tipe secara otomatis untuk mencegah bug. Konversi harus dilakukan secara eksplisit dengan sintaks `Tipe(nilai)`.

```go
var nilaiFloat float64 = 99.7

// Konversi float64 ke int (bagian desimal akan hilang)
var nilaiInt int = int(nilaiFloat)
fmt.Println(nilaiInt) // Output: 99

// Konversi int ke string (membutuhkan paket strconv)
var angka int = 100
var angkaStr string = strconv.Itoa(angka)
```

---

## 4. Mencetak Variabel dan Tipenya
```

Paket `fmt` adalah alat utama untuk menampilkan output.

- **`fmt.Println()`**: Mencetak nilai diikuti dengan baris baru.
- **`fmt.Printf()`**: Mencetak nilai sesuai dengan format ("verb") yang diberikan.
  - `%v`: Mencetak nilai dalam format default.
  - `%s`: Untuk string.
  - `%d`: Untuk desimal (integer).
  - `%f`: Untuk float.
  - `%t`: Untuk boolean.
  - `%c`: Untuk karakter (rune/byte).
  - **`%T`**: **Sangat berguna, untuk mencetak TIPE dari sebuah variabel.**

```go
package main

import "fmt"

func main() {
    nama := "Go Developer"
    umur := 7

    fmt.Printf("Nama: %s, Umur: %d\n", nama, umur)
    fmt.Printf("Tipe variabel 'nama' adalah: %T\n", nama)
    fmt.Printf("Tipe variabel 'umur' adalah: %T\n", umur)
}
```
