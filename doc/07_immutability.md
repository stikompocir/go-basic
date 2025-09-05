# 07: Pola Immutability pada Struct

Go tidak memiliki cara bawaan untuk mendeklarasikan sebuah `struct` sebagai *immutable* (kekal/tidak bisa diubah). Namun, kita bisa mencapai immutability dengan menerapkan beberapa pola desain yang memanfaatkan fitur-fitur bahasa Go.

### Prinsip Dasar: Pass-by-Value

Secara default, setiap kali Anda memberikan `struct` ke sebuah fungsi, Go akan membuat **salinan (copy)** dari struct tersebut. Fungsi tersebut akan beroperasi pada salinannya, bukan pada struct aslinya. Ini adalah fondasi dari immutability di Go.

```go
func ubahNama(p Pengguna, namaBaru string) {
    p.Nama = namaBaru // Ini hanya mengubah salinannya!
}

// ... di main
penggunaAsli := Pengguna{Nama: "Budi"}
ubahNama(penggunaAsli, "Siti")
fmt.Println(penggunaAsli.Nama) // Output: "Budi". Aslinya tidak berubah.
```

Masalahnya, jika kita menggunakan **pointer (`*Pengguna`)**, maka kita memberikan alamat memori, dan fungsi tersebut **bisa** mengubah struct aslinya. Jadi, mengandalkan pass-by-value saja tidak cukup.

### Pola untuk Mencapai Immutability Sejati

Untuk membuat sebuah `struct` benar-benar *immutable*, kita perlu mencegah perubahan data baik secara sengaja maupun tidak sengaja. Caranya adalah dengan **enkapsulasi**.

Langkah-langkahnya adalah sebagai berikut:

1.  **Gunakan Field yang Tidak Diekspor (Unexported Fields):**
    Buat semua field di dalam `struct` Anda menggunakan huruf kecil di awal (misal: `nama` bukan `Nama`). Ini akan mencegah kode di luar package untuk mengakses atau mengubah field tersebut secara langsung.

    ```go
    // di dalam package 'user'
    type Pengguna struct {
        id   int
        nama string // tidak bisa diakses dari luar package user
    }
    ```

2.  **Sediakan Fungsi Konstruktor (Constructor):**
    Buat sebuah fungsi publik (diawali huruf besar, misal: `NewPengguna`) yang akan membuat dan mengembalikan instance dari `struct` Anda. Ini adalah satu-satunya cara untuk membuat objek dengan data yang valid.

    ```go
    func NewPengguna(id int, nama string) Pengguna {
        return Pengguna{
            id:   id,
            nama: nama,
        }
    }
    ```

3.  **Sediakan Method Pengambil (Getter Methods):**
    Buat method publik untuk setiap field yang perlu dibaca oleh dunia luar. Method ini hanya mengembalikan nilai field, tanpa memberikan cara untuk mengubahnya.

    ```go
    func (p Pengguna) Nama() string {
        return p.nama
    }
    
    func (p Pengguna) ID() int {
        return p.id
    }
    ```

4.  **Gunakan Method "Wither" untuk Perubahan:**
    Jika Anda perlu "mengubah" data, jangan ubah struct yang ada. Sebaliknya, buat method yang mengembalikan **instance baru** dari struct dengan nilai yang sudah diperbarui. Pola ini sering disebut "Wither" (bukan Setter).

    ```go
    func (p Pengguna) WithNamaBaru(namaBaru string) Pengguna {
        return Pengguna{
            id:   p.id, // salin nilai lama
            nama: namaBaru, // gunakan nilai baru
        }
    }
    ```

Dengan pola ini, setiap instance dari `Pengguna` yang Anda buat akan efektif menjadi *immutable*. Setiap "perubahan" sebenarnya menghasilkan objek baru, menjaga objek lama tetap utuh. Ini membuat alur data dalam program Anda lebih mudah diprediksi dan aman, terutama dalam komputasi konkuren.

---

Contoh kode yang mengilustrasikan pola ini ada di `example20_immutability.go`.
