# Cara Struct Mempunyai Nilai Tanpa Konstruktor di Go

Go tidak memiliki "konstruktor" seperti bahasa berorientasi objek lainnya (Java, C++, C#). Sebaliknya, Go menyediakan beberapa cara yang fleksibel untuk menginisialisasi (memberi nilai awal) sebuah struct.

Misalkan kita punya struct ini:
```go
type User struct {
    ID     int
    Name   string
    Email  string
    Active bool
}
```

### 1. Zero Value (Nilai Nol)

Mendeklarasikan variabel struct tanpa nilai akan secara otomatis mengisinya dengan "nilai nol" (zero value) untuk setiap field.

- `int` menjadi `0`
- `string` menjadi `""` (string kosong)
- `bool` menjadi `false`
- pointer, slice, map menjadi `nil`

```go
var u User
// 'u' adalah struct yang valid dengan isi: 
// {ID:0, Name:"", Email:"", Active:false}

fmt.Printf("User Zero Value: %+v\n", u)

// Nilai bisa diisi setelah deklarasi
u.ID = 1
u.Name = "John Doe"
fmt.Printf("User setelah diisi: %+v\n", u)
```
Di Go, zero value adalah state yang valid, tidak seperti `null` di bahasa lain.

### 2. Struct Literal (Cara Paling Umum)

Ini adalah cara paling umum untuk membuat instance struct dengan nilai awal menggunakan kurung kurawal `{}`.

#### a. Dengan Nama Field (Sangat Direkomendasikan)

Secara eksplisit sebutkan nama field dan nilainya.

```go
// Inisialisasi dengan beberapa field (field lain akan menjadi zero value)
user1 := User{
    Name: "Alice",
    Email: "alice@example.com",
}

// Inisialisasi semua field
user2 := User{
    ID:     101,
    Name:   "Bob",
    Email:  "bob@example.com",
    Active: true,
}
```
**Keuntungan:** Mudah dibaca, tahan banting (robust) terhadap perubahan urutan field, dan fleksibel.

#### b. Tanpa Nama Field (Tidak Direkomendasikan)

Memberikan nilai sesuai urutan field dalam definisi struct.

```go
// HARUS sesuai urutan: ID, Name, Email, Active
user3 := User{102, "Charlie", "charlie@example.com", true}
```
**Kekurangan:** Rapuh (brittle) jika definisi struct berubah dan sulit dibaca.

### 3. Menggunakan Keyword `new`

Keyword `new(T)` mengalokasikan memori untuk tipe `T`, menginisialisasinya ke zero value, dan mengembalikan **pointer** ke sana (`*T`).

```go
// user4 memiliki tipe *User (pointer ke User)
user4 := new(User)

// 'user4' menunjuk ke struct User dengan zero value.
// Anda mengisi nilainya menggunakan pointer.
user4.ID = 103
user4.Name = "David"
```
Ini setara dengan `&User{}`. Komunitas Go lebih sering menggunakan `&User{}` karena lebih idiomatik.

### Pola "Constructor Function" di Go (Idiomatic Go)

Meskipun tidak ada konstruktor bawaan, praktik umum di Go adalah membuat fungsi pabrik (factory function) dengan nama `New...`.

Fungsi ini mengenkapsulasi logika pembuatan struct, termasuk validasi atau pengaturan nilai default.

```go
import "errors"

// NewUser bertindak sebagai "konstruktor"
func NewUser(name, email string) (*User, error) {
    if name == "" || email == "" {
        return nil, errors.New("name and email cannot be empty")
    }

    return &User{
        Name:   name,
        Email:  email,
        Active: true, // Nilai default
        ID:     generateID(), // Logika kompleks bisa disembunyikan di sini
    }, nil
}

// Contoh pemakaian:
newUser, err := NewUser("Eve", "eve@example.com")
if err != nil {
    // handle error
}
```

### Kesimpulan

Go tidak butuh konstruktor karena:
1.  **Zero Value** menyediakan instance yang valid.
2.  **Struct Literals** adalah cara yang jelas dan aman untuk inisialisasi.
3.  **Factory Function (`New...`)** adalah pola idiomatik untuk logika pembuatan yang kompleks.

```