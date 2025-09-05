# Pengaruh Embedding pada Method Set dan Implementasi Interface

Topik ini menyatukan tiga konsep inti Go: **embedding**, **method sets**, dan **interfaces**. Memahaminya sangat penting untuk merancang tipe data yang modular.

### 1. Fondasi: Method Set

Setiap tipe data di Go memiliki "method set". Aturannya berbeda untuk tipe nilai (`T`) dan tipe pointer (`*T`).

**Aturan Emas Method Set:**
1.  Method set dari tipe nilai **`T`** hanya berisi method dengan *value receiver* `(t T)`.
2.  Method set dari tipe pointer **`*T`** berisi method dengan *value receiver* `(t T)` **DAN** *pointer receiver* `(t *T)`.

Sebuah tipe mengimplementasikan interface jika method set-nya mencakup semua method dari interface tersebut.

### 2. Apa itu Embedding?

Embedding adalah mekanisme komposisi di mana sebuah struct "memiliki" struct lain. Method dari struct yang di-embed akan "dipromosikan" (promoted) seolah-olah menjadi method milik struct luar.

```go
type Notifier struct{}

func (n *Notifier) Send(message string) {
    fmt.Printf("Sending: %s\n", message)
}

// User "memiliki" Notifier.
type User struct {
    Name string
    Notifier // Embedding Notifier
}

// Pemakaian:
u := User{Name: "Alice"}
u.Send("Hello!") // Method Send() dipromosikan.
```

### 3. Pengaruh Embedding pada Method Set & Interface

Aturannya bergantung pada **apa yang Anda embed: sebuah nilai (`T`) atau sebuah pointer (`*T`)**.

Mari kita definisikan sebuah interface:
```go
type Sender interface {
    Send(message string)
}
```
Karena `Notifier` memiliki method `(*Notifier) Send(string)`, maka tipe `*Notifier` mengimplementasikan `Sender`.

#### Skenario 1: Embedding sebuah Nilai (`T`)

Kita embed `Notifier` (nilai) ke dalam `Admin`.

```go
type Admin struct {
    Level int
    Notifier // Embed sebuah nilai
}
```

- **Implementasi Interface:**
    - Apakah `*Admin` mengimplementasikan `Sender`? **YA**.
    - Apakah `Admin` (tipe nilai) mengimplementasikan `Sender`? **TIDAK**.

**Mengapa?** Method set dari `Admin` (nilai) hanya bisa mencakup method dengan value receiver. Karena `Send` memiliki pointer receiver `(*Notifier)`, method ini tidak termasuk dalam method set `Admin` untuk tujuan implementasi interface.

**Kode Pembuktian:**
```go
func Alert(s Sender) { s.Send("System alert!") }

admin := Admin{Level: 1}
// Alert(admin) // <-- GAGAL KOMPILASI!
Alert(&admin)  // <-- BERHASIL!
```

#### Skenario 2: Embedding sebuah Pointer (`*T`)

Kita embed `*Notifier` (pointer) ke dalam `SuperUser`.

```go
type SuperUser struct {
    Name string
    *Notifier // Embed sebuah pointer
}
```

- **Implementasi Interface:**
    - Apakah `*SuperUser` mengimplementasikan `Sender`? **YA**.
    - Apakah `SuperUser` (tipe nilai) mengimplementasikan `Sender`? **YA**.

**Mengapa?** Karena field yang di-embed sudah berupa pointer, Go dapat dengan mudah menggunakannya untuk memanggil method `Send` baik dari `SuperUser` maupun `*SuperUser`.

**Kode Pembuktian:**
```go
su := SuperUser{Name: "root", Notifier: &Notifier{}}
Alert(su)  // <-- BERHASIL!
Alert(&su) // <-- JUGA BERHASIL!
```

### Tabel Ringkasan

| Anda Embed... | Method pada Tipe Embed | `StructLuar` implement interface? | `*StructLuar` implement interface? |
| :--- | :--- | :---: | :---: |
| `T` (nilai) | `(t T)` (value receiver) | **Ya** | **Ya** |
| `T` (nilai) | `(t *T)` (pointer receiver) | **Tidak** | **Ya** |
| `*T` (pointer) | `(t *T)` (pointer receiver) | **Ya** | **Ya** |

### Kesimpulan dan Praktik Terbaik

1.  Embedding adalah komposisi, bukan inheritance.
2.  **Gotcha Utama**: Meng-embed sebuah **nilai** (`T`) yang method-nya memiliki **pointer receiver** (`*T`) akan menyebabkan hanya tipe pointer dari struct luar (`*StructLuar`) yang memenuhi interface.
3.  **Praktik Terbaik**: Jika tujuan Anda meng-embed tipe adalah untuk memenuhi interface, seringkali **lebih aman dan fleksibel untuk meng-embed sebuah pointer (`*T`)**. Ini memastikan baik `StructLuar` maupun `*StructLuar` akan memenuhi interface.

```
