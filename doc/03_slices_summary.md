Slice adalah sebuah struct kecil yang bertindak sebagai
  "penunjuk" atau "deskriptor" untuk segmen dari sebuah
  array. Anggap saja slice sebagai sebuah remote control
  untuk TV (datanya), bukan TV itu sendiri.

  Di Balik Layar: Struktur Header Slice

  Setiap variabel slice sebenarnya adalah sebuah header yang
  memiliki tiga komponen:

   1. Pointer: Sebuah alamat memori yang menunjuk ke elemen
      pertama dari underlying array yang bisa diakses oleh
      slice.
   2. Length (Panjang): Jumlah elemen yang ada di dalam
      slice.
   3. Capacity (Kapasitas): Ukuran total dari underlying
      array, dihitung mulai dari pointer slice sampai ke
      akhir array tersebut.

  Mari kita visualisasikan. Bayangkan kita punya array di
  memori:

   1 Underlying Array di Memori:
   2 +----+----+----+----+----+
   3 | 10 | 20 | 30 | 40 | 50 |
   4 +----+----+----+----+----+
   5   ^    ^    ^    ^    ^
   6   |    |    |    |    |
   7 Index 0    1    2    3    4

  Sekarang, kita buat sebuah slice: s := array[1:3]

  Go akan membuat sebuah Slice Header untuk s yang terlihat
  seperti ini:

   1 Slice Header 's':
   2 ---------------------------------
   3 | Pointer | ----> (menunjuk ke alamat memori
     dari nilai '20')
   4 | Length  | 2
   5 | Capacity| 4
   6 ---------------------------------

   - Pointer-nya menunjuk ke index 1 dari array (nilai 20).
   - Length-nya 2, karena s berisi [20, 30].
   - Capacity-nya 4, karena dari 20, masih ada 4 elemen yang
     tersisa di underlying array (20, 30, 40, 50).

  Bagaimana Operasi Slice Bekerja dengan Struktur Ini?

   - Membaca/Menulis Elemen (`s[0] = 99`):
       1. Go melihat header s.
       2. Ia mengikuti pointer ke alamat memori 20.
       3. Ia menambahkan offset 0 (karena index-nya [0]).
       4. Ia mengubah nilai di alamat memori tersebut
          menjadi 99.
       5. Karena array dan s menunjuk ke lokasi memori yang
          sama, keduanya sekarang "melihat" perubahan
          tersebut. array menjadi [10, 99, 30, 40, 50].

   - Membuat Slice Baru (`s2 := s[1:]`):
       1. Go tidak menyalin data array sama sekali.
       2. Ia membuat Slice Header baru untuk s2.
       3. Pointer s2 diatur untuk menunjuk ke elemen
          berikutnya setelah s, yaitu 30.
       4. len dan cap untuk s2 dihitung ulang berdasarkan
          posisi pointer baru ini.

   - Append (`s = append(s, ...)`):
       1. Jika kapasitas masih cukup: Go mengikuti pointer,
          maju sebanyak len, dan menulis nilai baru di slot
          memori yang kosong di underlying array.
       2. Jika kapasitas tidak cukup: Ini langkah besarnya.
          a. Go membuat array baru yang lebih besar di lokasi
   memori yang benar-benar baru.
          b. Semua elemen dari array lama disalin ke array
  baru.
          c. Nilai yang di-append ditambahkan di akhir array
  baru.
          d. Pointer di header slice s diperbarui untuk
  menunjuk ke array baru ini.

  Inilah sebabnya slice terasa dinamis. Bukan slice-nya yang
  membesar, tetapi header-nya bisa "ditukar" untuk menunjuk
  ke array baru yang lebih besar saat dibutuhkan.

# Ringkasan Lengkap: Slice di Go

Slice adalah tipe data yang paling sering digunakan di Go untuk mengelola daftar data yang dinamis. Slice adalah pembungkus (wrapper) yang fleksibel dan efisien di atas sebuah array.

---

## 1. Konsep Dasar

- **Ukuran Dinamis:** Tidak seperti array, ukuran slice bisa bertambah dan berkurang.
- **Reference Type:** Slice merujuk ke sebuah *underlying array*. Mengubah elemen dalam sebuah slice akan mengubah nilai di array aslinya. Mengirim slice ke fungsi sangat efisien karena hanya menyalin *header*-nya, bukan seluruh datanya.
- **Length (`len`)**: Jumlah elemen yang saat ini ada di dalam slice.
- **Capacity (`cap`)**: Jumlah elemen yang bisa ditampung oleh *underlying array* (dihitung dari elemen pertama slice) sebelum Go perlu membuat array baru yang lebih besar.

```go
// Membuat slice dari sebuah array
angka := [5]int{10, 20, 30, 40, 50}

// s berisi elemen dari index 1 sampai sebelum index 4
s := angka[1:4] // s is [20, 30, 40]

fmt.Printf("len=%d, cap=%d\n", len(s), cap(s)) // len=3, cap=4

// Mengubah slice akan mengubah array asli
s[0] = 99 // angka sekarang menjadi [10, 99, 30, 40, 50]
```

---

## 2. Mengiris (Slicing)

Slicing adalah cara untuk membuat slice baru dari slice yang sudah ada. Sintaksnya adalah `slice[low:high]`.

- `s[low:high]`: Mengambil dari index `low` sampai sebelum `high`.
- `s[:high]`: Mengambil dari awal (index 0) sampai sebelum `high`.
- `s[low:]`: Mengambil dari index `low` sampai akhir.
- `s[:]`: Membuat referensi baru ke seluruh elemen slice.

---

## 3. Modifikasi Umum

### Menambah Elemen
Selalu gunakan fungsi `append()` bawaan. Jika kapasitas tidak cukup, `append` akan membuat array baru yang lebih besar secara otomatis.
```go
s := []int{1, 2}
s = append(s, 3, 4) // s sekarang [1, 2, 3, 4]
```

### Menghapus Elemen
Go tidak punya fungsi `delete()` khusus. Cara yang umum (idiom) adalah menggunakan `append` untuk menggabungkan bagian sebelum dan sesudah elemen yang ingin dihapus.

```go
// Menghapus elemen di index `i`
s = append(s[:i], s[i+1:]...)

// Contoh: hapus elemen di index 2
letters := []string{"A", "B", "C", "D"}
letters = append(letters[:2], letters[3:]...) // letters menjadi ["A", "B", "D"]
```

---

## 4. Praktik Terbaik (Best Practices)

### Menyalin Slice
Jika Anda butuh salinan slice yang benar-benar independen, **jangan** gunakan `s2 := s1`. Gunakan fungsi `copy()`.

```go
// Cara yang benar untuk membuat salinan independen
s1 := []int{1, 2, 3}
s2 := make([]int, len(s1))
copy(s2, s1)

s2[0] = 99 // s1 tidak akan berubah
```

### Pra-alokasi Kapasitas
Jika Anda tahu ukuran slice di awal, buat dengan kapasitas yang cukup menggunakan `make`. Ini jauh lebih efisien daripada membiarkan `append` melakukan realokasi berulang kali.

```go
// Efisien: tidak ada realokasi saat loop
s := make([]int, 0, 1000) // len=0, cap=1000
for i := 0; i < 1000; i++ {
    s = append(s, i)
}
```

### Waspada Efek Samping `append`
Saat sebuah slice turunan di-`append` dan kapasitasnya masih cukup, ia akan **menimpa data di underlying array induknya**.

```go
parent := []int{1, 2, 3, 4, 5}
child := parent[:2] // len=2, cap=5. Isinya [1, 2]

child = append(child, 99) // Kapasitas masih cukup
// child sekarang [1, 2, 99]
// parent sekarang [1, 2, 99, 4, 5] <-- NILAI 3 TERTIMPA!
```

### Solusi: Batasi Kapasitas dengan `s[low:high:max]`
Untuk mencegah efek samping di atas, batasi kapasitas slice turunan saat membuatnya.

```go
parent := []int{1, 2, 3, 4, 5}
// Buat child dengan len=2 dan cap=2
child := parent[:2:2] 

child = append(child, 99) // Kapasitas tidak cukup, Go buat array baru
// child sekarang [1, 2, 99]
// parent TETAP AMAN: [1, 2, 3, 4, 5]
```
