
# 04: Structs, Methods, dan Interfaces

Ini adalah tiga serangkai yang menjadi inti dari "rasa" Go. Jika `slices` dan `maps` adalah tentang bagaimana kita mengorganisir data, maka `structs`, `methods`, dan `interfaces` adalah tentang bagaimana kita mengorganisir *perilaku* dan *logika* program.

## 1. Structs

Secara sederhana, **struct** adalah kumpulan dari berbagai *field* (atau properti) yang kita definisikan sendiri. Anggap saja ini seperti "cetakan" untuk sebuah tipe data baru.

Misalnya, jika kita ingin merepresentasikan seorang `Pengguna`, kita bisa membuat `struct` seperti ini:

```go
type Pengguna struct {
    ID        int
    Nama      string
    Email     string
    IsAktif   bool
}
```

Dengan ini, kita telah membuat tipe data baru bernama `Pengguna`.

### Kapan Menggunakan Struct?

Gunakan `struct` ketika Anda perlu mengelompokkan data yang saling berhubungan. Daripada memiliki variabel terpisah seperti `namaPengguna`, `emailPengguna`, lebih baik satukan dalam satu `struct Pengguna`.

## 2. Methods

**Method** adalah fungsi yang "melekat" pada sebuah `struct`. Method ini bisa mengakses dan memanipulasi data (field) dari struct tersebut.

Perhatikan sintaksnya yang sedikit berbeda dari fungsi biasa. Kita mendeklarasikan "penerima" (receiver) method di antara kata kunci `func` dan nama method.

```go
import "fmt"

// 'p' adalah receiver dengan tipe *Pengguna (pointer)
func (p *Pengguna) Sapa() {
    fmt.Printf("Halo, nama saya %s!
", p.Nama)
}

// Method untuk mengubah status
func (p *Pengguna) Aktifkan() {
    p.IsAktif = true
}
```

**Pointer vs Value Receiver:**
- **Pointer Receiver (`*T`)**: Method bisa mengubah nilai field di dalam struct. Ini yang paling umum digunakan karena efisien (tidak perlu menyalin seluruh struct).
- **Value Receiver (`T`)**: Method hanya mendapatkan salinan dari struct. Perubahan tidak akan terlihat di luar method. Berguna jika Anda hanya perlu membaca data.

## 3. Interfaces

**Interface** adalah sebuah "kontrak". Ia mendefinisikan sekumpulan *method* yang harus dimiliki oleh sebuah tipe data agar bisa dianggap sebagai bagian dari interface tersebut.

Contoh, kita bisa membuat interface `Bentuk` yang harus memiliki method `HitungLuas()`:

```go
type Bentuk interface {
    HitungLuas() float64
}
```

Sekarang, tipe data apa pun (misalnya `Persegi` atau `Lingkaran`) yang memiliki method `HitungLuas() float64` secara otomatis akan dianggap sebagai tipe `Bentuk`. Go melakukan ini secara implisit, tidak perlu deklarasi `implements` seperti di bahasa lain.

### Kenapa Interface Sangat Berguna?

Interface memungkinkan kita menulis fungsi yang lebih fleksibel dan umum. Kita bisa membuat fungsi yang menerima `Bentuk` sebagai argumen, dan fungsi tersebut bisa bekerja dengan `Persegi`, `Lingkaran`, atau bentuk apa pun di masa depan, selama mereka memenuhi "kontrak" interface `Bentuk`.

---

Selanjutnya, kita akan melihat bagaimana ketiga konsep ini bekerja sama dalam file `example17_structs_methods.go`.
