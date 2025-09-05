# Membuat Struct dengan Type Parameter (Go Generics)

Kemampuan untuk membuat struct dan fungsi dengan *type parameter* adalah fitur **Generics** yang diperkenalkan di **Go 1.18**. Fitur ini memungkinkan penulisan kode yang fleksibel dan dapat digunakan kembali (reusable) tanpa mengorbankan keamanan tipe (type safety).

### Latar Belakang: Masalah Sebelum Generics

Sebelumnya, untuk membuat data struktur yang bisa menampung tipe data apa pun, kita harus menggunakan `interface{}` (sekarang aliasnya `any`). Hal ini menyebabkan dua masalah:

1.  **Duplikasi Kode**: Kita harus membuat implementasi terpisah untuk setiap tipe (misal: `IntStack`, `StringStack`).
2.  **Tidak Type-Safe**: Menggunakan `any` memaksa kita melakukan *type assertion* saat mengambil data, yang bisa menyebabkan *panic* saat runtime jika tipe datanya salah.

### Solusi: Struct dengan Type Parameter

Dengan generics, kita bisa mendefinisikan sebuah struct sekali dan menggunakannya untuk tipe data apa pun dengan aman.

#### Sintaksis Dasar

Sintaksisnya adalah dengan menambahkan kurung siku `[]` setelah nama struct untuk mendeklarasikan type parameter.

```go
type NamaStruct[NamaParameter BatasanParameter] struct { 
    // ... field menggunakan NamaParameter
}
```

- **`NamaParameter`**: Placeholder untuk tipe data, biasanya satu huruf kapital (`T`, `K`, `V`).
- **`BatasanParameter` (Constraint)**: Aturan untuk tipe data yang boleh digunakan. `any` adalah batasan paling umum, artinya "tipe apa saja boleh".

#### Contoh: Generic Stack

Berikut adalah cara membuat `Stack` yang generik dan type-safe.

```go
package main

import "fmt"

// Mendefinisikan struct Stack dengan type parameter T.
// T bisa berupa tipe apa saja (any).
type Stack[T any] struct {
    items []T
}

// Method Push menggunakan T sebagai tipe parameter.
func (s *Stack[T]) Push(item T) {
    s.items = append(s.items, item)
}

// Method Pop mengembalikan nilai dengan tipe T.
func (s *Stack[T]) Pop() (T, bool) {
    if len(s.items) == 0 {
        var zero T // Membuat "zero value" dari tipe T
        return zero, false
    }
    item := s.items[len(s.items)-1]
    s.items = s.items[:len(s.items)-1]
    return item, true
}

func main() {
    // --- Menggunakan Stack untuk INT ---
    // 1. Instansiasi: Tentukan bahwa T adalah int.
    intStack := Stack[int]{}
    intStack.Push(10)
    intStack.Push(20)

    // 3. Pop: Mengembalikan int, tidak perlu type assertion.
    val, ok := intStack.Pop()
    if ok {
        fmt.Printf("Popped int: %d (Tipe: %T)\n", val, val)
    }

    fmt.Println("--------------------")

    // --- Menggunakan Stack untuk STRING ---
    // 1. Instansiasi: Tentukan bahwa T adalah string.
    stringStack := Stack[string]{}
    stringStack.Push("hello")
    stringStack.Push("world")

    // 3. Pop: Mengembalikan string.
    strVal, ok := stringStack.Pop()
    if ok {
        fmt.Printf("Popped string: %s (Tipe: %T)\n", strVal, strVal)
    }
}
```

**Output:**
```
Popped int: 20 (Tipe: int)
--------------------
Popped string: world (Tipe: string)
```

### Keuntungan Utama

1.  **Type Safety**: Compiler memastikan tipe data yang benar saat kompilasi, mencegah *panic*.
2.  **Code Reusability**: Tulis logika sekali, gunakan untuk banyak tipe.
3.  **Readability**: Kode lebih bersih tanpa `interface{}` dan type assertion.

### Batasan (Constraints) yang Lebih Spesifik

Anda bisa mendefinisikan batasan sendiri menggunakan interface untuk memastikan sebuah tipe memiliki method atau perilaku tertentu.

```go
// Definisikan interface sebagai constraint
type Number interface {
    int | int32 | int64 | float32 | float64
}

// Fungsi generik yang hanya menerima tipe yang memenuhi constraint Number
func Sum[T Number](values []T) T {
    var total T
    for _, v := range values {
        total += v
    }
    return total
}
```
Ini memungkinkan Anda menulis fungsi generik yang bisa melakukan operasi spesifik (seperti `+`) pada tipe-tipe yang diizinkan.

```