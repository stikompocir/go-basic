# Bug Karena Referensi Bersama di Struct (Shallow Copy vs Deep Copy)

Ya, ketika sebuah struct memiliki field yang merupakan tipe pointer (seperti slice, map, atau pointer `*T`), ini bisa menjadi sumber bug logika yang umum. Bug ini muncul karena penyalinan struct secara default adalah **Shallow Copy** (salinan dangkal).

Ini bukan bug pada Go, melainkan bug logika karena beberapa struct tanpa disadari berbagi dan memodifikasi data yang sama.

### Masalah Inti: Berbagi Referensi Tanpa Disadari

Ketika Anda menyalin sebuah struct, Anda hanya menyalin nilai-nilai di dalam field-nya. Untuk slice atau map, nilai ini adalah *pointer* (atau lebih tepatnya, *header*) yang menunjuk ke data yang sebenarnya di memori. Hasilnya, kedua struct (asli dan salinan) akan menunjuk ke data yang sama.

Mari kita lihat contohnya:

```go
type UserProfile struct {
    Name    string   // Tipe nilai
    Friends []string // Tipe referensi
}
```

**Skenario Bug:**

```go
package main

import "fmt"

func main() {
    // 1. Buat profil asli
    alexProfile := UserProfile{
        Name:    "Alex",
        Friends: []string{"Bob", "Charlie"},
    }

    // 2. Buat "salinan" (ini adalah SHALLOW COPY)
    templateProfile := alexProfile
    templateProfile.Name = "New User"

    fmt.Println("---", "Mengubah Template", "---")

    // 3. Modifikasi daftar teman di template
    templateProfile.Friends[0] = "DELETED"
    templateProfile.Friends = append(templateProfile.Friends, "David")

    // 4. Lihat hasilnya
    fmt.Printf("Template (setelah diubah): %%+v\n", templateProfile) // <-- BUG!
    fmt.Printf("Profil Alex (setelah template diubah): %%+v\n", alexProfile) // <-- BUG!
}
```

**Output Program:**

```
---"Mengubah Template"---
Template (setelah diubah): {Name:New User Friends:[DELETED Charlie David]}
Profil Alex (setelah template diubah): {Name:New User Friends:[DELETED Charlie David]}
```

**Bug:** Profil `alexProfile` secara tak terduga ikut berubah karena `alexProfile.Friends` dan `templateProfile.Friends` menunjuk ke array data yang sama di memori.

### Solusi: Deep Copy (Salinan Mendalam)

Untuk menghindari ini, Anda harus membuat **salinan mendalam (deep copy)**, yaitu membuat salinan baru dari data yang ditunjuk oleh slice/map/pointer.

**Cara Memperbaiki Kode:**

```go
package main

import "fmt"

func main() {
    alexProfile := UserProfile{
        Name:    "Alex",
        Friends: []string{"Bob", "Charlie"},
    }

    // --- DEEP COPY ---
    templateProfile := UserProfile{
        Name: "New User",
        // 1. Buat slice baru dengan kapasitas yang cukup
        Friends: make([]string, len(alexProfile.Friends)),
    }
    // 2. Salin setiap elemen dari slice asli ke slice baru
    copy(templateProfile.Friends, alexProfile.Friends)

    fmt.Println("---", "Mengubah Template (dengan Deep Copy)", "---")

    // Modifikasi sekarang aman
    templateProfile.Friends[0] = "DELETED"
    templateProfile.Friends = append(templateProfile.Friends, "David")

    fmt.Printf("Template (setelah diubah): %%+v\n", templateProfile)
    fmt.Printf("Profil Alex (setelah template diubah): %%+v\n", alexProfile) // <-- TETAP AMAN!
}
```

**Output yang Benar:
```
---"Mengubah Template (dengan Deep Copy)" ---
Template (setelah diubah): {Name:New User Friends:[DELETED Charlie David]}
Profil Alex (setelah template diubah): {Name:Alex Friends:[Bob Charlie]}
```

### Pola Idiomatik: Method `Clone()` atau `Copy()`

Untuk struct kompleks, praktik terbaiknya adalah menyediakan method `Clone()` yang menangani logika deep copy.

```go
func (up *UserProfile) Clone() *UserProfile {
    newProfile := &UserProfile{
        Name: up.Name,
        Friends: make([]string, len(up.Friends)),
    }
    copy(newProfile.Friends, up.Friends)
    return newProfile
}

// Pemakaian:
// templateProfile := alexProfile.Clone()
```

### Kesimpulan

- **Waspada**: Sadari ketika struct Anda berisi slice, map, atau pointer.
- **Asumsi**: Anggap penyalinan struct (`b := a`) adalah **shallow copy**.
- **Tindakan**: Jika salinan perlu dimodifikasi secara independen, lakukan **deep copy** untuk field-field referensi.
- **Praktik Terbaik**: Buat method `Clone()` untuk menyediakan API yang aman dan dapat digunakan kembali.
