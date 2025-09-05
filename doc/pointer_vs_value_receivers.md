# Kapan Sebaiknya Menggunakan Pointer Receiver vs Value Receiver

Memilih antara *value receiver* dan *pointer receiver* adalah keputusan penting dalam Go yang memengaruhi performa dan kebenaran (correctness) program.

### Ringkasan Singkat (TL;DR)

Gunakan **Pointer Receiver** (`*T`) jika:
1.  Anda **perlu mengubah (mutate) state** dari receiver.
2.  Struct Anda **berukuran besar** dan Anda ingin menghindari biaya penyalinan (copy) data.
3.  Anda ingin menjaga **konsistensi**—jika satu method butuh pointer, buat semua method menggunakan pointer.

Gunakan **Value Receiver** (`T`) jika:
1.  Anda **tidak perlu mengubah state** dari receiver.
2.  Struct Anda **berukuran kecil** dan biaya penyalinan murah.
3.  Anda ingin menjamin method **tidak akan mengubah** state asli (immutability).
4.  Tipe dasarnya adalah `slice`, `map`, atau `channel` yang sudah bersifat seperti referensi.

---


### Penjelasan Mendalam

#### 1. Pertimbangan Utama: Modifikasi State

Ini adalah aturan paling krusial. Jika method perlu mengubah data pada struct, Anda **wajib** menggunakan pointer receiver.

*   **Value Receiver (`func (s MyStruct) MethodName()`)**: Menerima **salinan (copy)** dari struct. Perubahan hanya berlaku pada salinan.
*   **Pointer Receiver (`func (s *MyStruct) MethodName()`)**: Menerima **alamat memori (pointer)** ke struct. Perubahan akan memengaruhi nilai asli.

**Contoh Praktis:**

```go
package main

import "fmt"

type Counter struct {
	value int
}

// Menggunakan Value Receiver (TIDAK AKAN BEKERJA SESUAI HARAPAN)
func (c Counter) IncrementValue() {
	c.value++ // Hanya mengubah salinan 'c'
	fmt.Printf("Inside IncrementValue: %d\n", c.value)
}

// Menggunakan Pointer Receiver (BENAR)
func (c *Counter) IncrementPointer() {
	c.value++ // Mengubah nilai pada alamat memori 'c'
	fmt.Printf("Inside IncrementPointer: %d\n", c.value)
}

func main() {
	// Skenario Value Receiver
	counter1 := Counter{value: 10}
	fmt.Printf("Before IncrementValue: %d\n", counter1.value)
	counter1.IncrementValue()
	fmt.Printf("After IncrementValue: %d\n", counter1.value) // Nilai tidak berubah!

	fmt.Println("--------------------")

	// Skenario Pointer Receiver
	counter2 := Counter{value: 10}
	fmt.Printf("Before IncrementPointer: %d\n", counter2.value)
	counter2.IncrementPointer() // Go otomatis melakukan &counter2
	fmt.Printf("After IncrementPointer: %d\n", counter2.value) // Nilai berubah!
}
```

**Output:**
```
Before IncrementValue: 10
Inside IncrementValue: 11
After IncrementValue: 10
--------------------
Before IncrementPointer: 10
Inside IncrementPointer: 11
After IncrementPointer: 11
```

#### 2. Pertimbangan Performa: Biaya Penyalinan (Copy Cost)

Setiap pemanggilan method dengan value receiver akan menyalin seluruh data struct.

*   **Struct Kecil**: Biaya penyalinan beberapa `int` atau `string` sangat murah.
*   **Struct Besar**: Menyalin struct dengan array besar atau banyak field akan memakan memori dan waktu CPU. Memberikan pointer (yang ukurannya tetap) jauh lebih efisien.

**Aturan praktis:** Jika struct Anda lebih besar dari beberapa "kata" mesin (machine words), gunakan pointer receiver.

#### 3. Pertimbangan Konsistensi

Praktik terbaik di Go adalah menjaga konsistensi. Jika ada satu saja method yang memerlukan pointer receiver, sebaiknya semua method untuk tipe tersebut juga menggunakan pointer receiver. Ini membuat API lebih jelas dan dapat diprediksi.

### Kapan Value Receiver Tetap Pilihan yang Baik?

1.  **Immutability**: Menjamin bahwa method tidak akan mengubah state asli.
2.  **Tipe Bawaan**: `map`, `slice`, dan `channel` sudah bertindak seperti referensi ke data dasarnya, sehingga seringkali tidak memerlukan pointer. (Pengecualian: untuk mengubah header slice dengan `append`, Anda perlu pointer `*[]T`).

### Kesimpulan: Pedoman Praktis

| Kondisi | Gunakan Pointer Receiver (`*T`) | Gunakan Value Receiver (`T`) |
| :--- | :---: | :---: |
| **Perlu mengubah state?** | **YA** | TIDAK |
| **Struct berukuran besar?** | **YA** | TIDAK |
| **Perlu konsistensi API?** | **YA** (jika ada method lain pakai pointer) | YA (jika semua method lain pakai value) |
| **Tipe adalah `map` atau `slice`?** | JARANG | **YA** (biasanya cukup) |
| **Ingin menjamin tidak ada perubahan?** | TIDAK | **YA** |

Secara umum, di proyek dunia nyata, **pointer receiver jauh lebih umum digunakan**.
