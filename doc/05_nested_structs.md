# 05: Nested dan Embedded Structs

Seperti yang telah dibahas, sebuah `struct` bisa berisi `struct` lain. Ini adalah cara Go untuk membangun tipe data yang kompleks dari tipe yang lebih sederhana, sebuah konsep yang dikenal sebagai **komposisi**.

## 1. Nested Struct (Komposisi)

Ini adalah cara yang paling lugas. Anda mendeklarasikan sebuah field di dalam struct, dan tipe dari field tersebut adalah struct lain.

**Contoh:** Seorang `Karyawan` "memiliki" sebuah `Alamat`.

```go
type Alamat struct {
    Jalan  string
    Kota   string
    Provinsi string
}

type Karyawan struct {
    Nama         string
    Posisi       string
    InfoKontak   Alamat // Field 'InfoKontak' adalah sebuah struct Alamat
}
```

Untuk mengakses field dari `Alamat`, Anda harus melalui field `InfoKontak` terlebih dahulu:

```go
// Membuat instance
karyawan1 := Karyawan{
    Nama:   "Budi",
    Posisi: "Software Engineer",
    InfoKontak: Alamat{
        Jalan:  "Jl. Merdeka No. 10",
        Kota:   "Jakarta",
        Provinsi: "DKI Jakarta",
    },
}

// Mengakses data
fmt.Println(karyawan1.InfoKontak.Kota) // Output: Jakarta
```

## 2. Embedded Struct (Embedding)

Embedding adalah fitur unik di Go. Anda menyertakan sebuah struct sebagai field *tanpa nama*.

**Contoh:** Kita bisa menganggap `Manajer` "adalah seorang" `Karyawan` dengan tambahan properti.

```go
type Orang struct {
    Nama string
    Umur int
}

// Struct Manajer me-"embed" struct Orang.
// Perhatikan tidak ada nama field untuk Orang.
type Manajer struct {
    Orang      // Embedded struct
    Posisi     string
    Departemen string
}
```

Keuntungannya adalah, field dari `struct` yang di-embed (`Orang`) bisa diakses langsung dari `struct` luar (`Manajer`), seolah-olah field tersebut miliknya.

```go
// Membuat instance
manajer1 := Manajer{
    Orang: Orang{
        Nama: "Siti",
        Umur: 35,
    },
    Posisi:     "Engineering Manager",
    Departemen: "Teknologi",
}

// Mengakses field dari Orang secara langsung
fmt.Println(manajer1.Nama) // Output: Siti. Tidak perlu manajer1.Orang.Nama
fmt.Println(manajer1.Umur) // Output: 35

// Mengakses field Manajer
fmt.Println(manajer1.Posisi) // Output: Engineering Manager
```

Embedding adalah cara Go untuk mencapai sesuatu yang mirip dengan *inheritance* (pewarisan) di bahasa OOP lain, namun dengan cara yang lebih eksplisit dan fleksibel.

---

Contoh praktis dari kedua pendekatan ini ada di file `example18_nested_structs.go`.
