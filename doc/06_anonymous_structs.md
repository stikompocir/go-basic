# 06: Anonymous Structs

Anonymous struct adalah `struct` yang dideklarasikan tanpa nama tipe. Ia didefinisikan secara `inline`, tepat di tempat ia akan digunakan.

### Ciri Khas

Sintaksnya terlihat seperti ini:

```go
variabel := struct {
    // field-field didefinisikan di sini
    Nama  string
    Nilai int
}{
    // nilai-nilai diinisialisasi di sini
    Nama:  "Contoh",
    Nilai: 100,
}
```

Perhatikan bahwa `struct { ... }` langsung mengikuti deklarasi variabel, tanpa ada nama tipe di antaranya.

### Kapan Sebaiknya Digunakan?

Anonymous struct sangat ideal untuk data yang bersifat sementara dan hanya digunakan dalam lingkup yang sangat terbatas (biasanya di dalam satu fungsi).

**Kasus penggunaan utama:**

1.  **Parsing JSON/YAML Parsial:** Ini adalah skenario yang paling umum. Terkadang, Anda menerima data JSON yang kompleks, tetapi Anda hanya memerlukan 2-3 field saja. Membuat `struct` bernama untuk kasus ini terasa berlebihan. Dengan anonymous struct, Anda bisa mendefinisikan struktur yang Anda butuhkan untuk mem-parsing data tersebut saat itu juga.

2.  **Data Terstruktur untuk Template:** Saat mengirim data ke template (misalnya `html/template`), Anda seringkali perlu menggabungkan data dari berbagai sumber ke dalam satu struktur. Anonymous struct adalah cara yang rapi untuk melakukan ini tanpa harus membuat tipe baru.

3.  **Tabel Tes:** Dalam menulis tes, kadang Anda perlu membuat serangkaian kasus uji (test cases) dalam bentuk tabel. Anonymous struct sangat cocok untuk mendefinisikan struktur dari setiap baris dalam tabel tes tersebut.

### Keuntungan

-   **Mencegah Polusi Namespace:** Anda tidak perlu membuat nama tipe baru yang hanya akan digunakan sekali, sehingga kode Anda tetap bersih.
-   **Lokalitas:** Definisi struktur data berada tepat di tempat ia digunakan, membuatnya lebih mudah dibaca dan dipahami dalam konteks tersebut.

### Kelemahan

-   **Tidak Dapat Digunakan Kembali (Not Reusable):** Karena tidak memiliki nama, Anda tidak bisa menggunakannya kembali di bagian lain dari kode Anda. Jika Anda menemukan diri Anda mendefinisikan anonymous struct yang sama di beberapa tempat, itu adalah pertanda jelas bahwa Anda seharusnya membuat `struct` bernama.

---

Contoh praktis, terutama untuk parsing JSON, dapat dilihat di file `example19_anonymous_structs.go`.
