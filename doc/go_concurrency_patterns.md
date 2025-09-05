# Pola Konkurensi di Go: Pipeline, Fan-Out, dan Fan-In

Pola konkurensi seperti Pipeline, Fan-Out, dan Fan-In adalah teknik yang sangat kuat di Go untuk membangun alur pemrosesan data yang efisien dan dapat diskalakan dengan memanfaatkan semua core CPU yang tersedia.

## Analogi Pabrik Perakitan

Untuk memahami konsep ini, bayangkan sebuah pabrik perakitan mobil:

-   **Pipeline**: Jalur perakitan itu sendiri, di mana setiap stasiun melakukan satu tugas spesifik (memasang rangka, memasang roda, mengecat). Di Go, setiap stasiun adalah **goroutine**, dan mobil yang bergerak di antara stasiun berada di dalam **channel**.
-   **Fan-Out**: Jika satu stasiun (misalnya, pemasangan roda) lambat, kita bisa membuat beberapa stasiun identik untuk mengerjakan tugas yang sama secara paralel. Ini disebut **Fan-Out**. Satu goroutine mendistribusikan pekerjaan ke banyak goroutine pekerja.
-   **Fan-In**: Setelah pekerjaan paralel selesai, hasilnya perlu dikumpulkan kembali ke satu jalur utama untuk diproses lebih lanjut. Ini disebut **Fan-In**. Satu goroutine mengumpulkan hasil dari banyak goroutine pekerja.

## Contoh Implementasi: Menghitung Kuadrat Angka

Berikut adalah contoh kode lengkap yang mengimplementasikan pola-pola ini untuk menghitung kuadrat dari serangkaian angka.

### Kode Lengkap (`concurrency_pipeline_example.go`)

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

// 1. Generator (Stage 1 Pipeline)
// Mengubah serangkaian integer menjadi sebuah channel.
func generator(nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		for _, n := range nums {
			out <- n
		}
		close(out) // Penting: tutup channel setelah semua data dikirim
	}()
	return out
}

// 2. Worker (Bagian dari Fan-Out)
// Menerima angka dari channel `in`, menghitung kuadratnya, dan mengirim ke channel `out`.
func worker(id int, in <-chan int, out chan<- int) {
	// Penting: Tutup channel output setelah worker selesai.
	// Ini akan memberi sinyal pada `fanIn` bahwa tidak ada lagi data dari worker ini.
	defer close(out)
	for n := range in {
		fmt.Printf("Worker %d memproses angka %d\n", id, n)
		time.Sleep(time.Millisecond * 500) // Simulasi pekerjaan berat
		out <- n * n
	}
}

// 3. FanIn (Pengumpul Hasil)
// Mengumpulkan data dari banyak channel input menjadi satu channel output.
func fanIn(channels ...<-chan int) <-chan int {
	var wg sync.WaitGroup
	out := make(chan int)

	// Fungsi untuk menyalin dari satu channel input ke channel output
	output := func(c <-chan int) {
		for n := range c {
			out <- n
		}
		wg.Done()
	}

	wg.Add(len(channels))
	for _, c := range channels {
		go output(c)
	}

	// Goroutine untuk menutup channel `out` setelah semua pekerjaan selesai.
	// Ini krusial untuk mencegah deadlock.
	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

func main() {
	// ---
	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	numWorkers := 3

	// ---

	// 1. Stage 1: Buat channel dari data kita.
	inCh := generator(numbers...)

	// 2. Stage 2 (Fan-Out): Buat worker dan channel output mereka.
	workerOutChannels := make([]<-chan int, numWorkers)
	for i := 0; i < numWorkers; i++ {
		outCh := make(chan int)
		workerOutChannels[i] = outCh
		go worker(i+1, inCh, outCh)
	}

	// 3. Stage 3 (Fan-In): Gabungkan semua hasil dari worker.
	finalCh := fanIn(workerOutChannels...)

	// ---

	// Tampilkan hasilnya
	for result := range finalCh {
		fmt.Printf("Hasil akhir diterima: %d\n", result)
	}

	fmt.Println("Selesai.")
}
```

### Pelajaran Penting: Menghindari Deadlock

Versi awal dari kode ini mengalami `deadlock`. Ini terjadi karena:
1.  `worker` tidak pernah menutup channel outputnya.
2.  Akibatnya, goroutine di dalam `fanIn` menunggu selamanya data dari channel `worker` yang tidak akan pernah ditutup.
3.  Karena goroutine `fanIn` menunggu, mereka tidak pernah memanggil `wg.Done()`.
4.  `wg.Wait()` tidak akan pernah selesai, dan channel `finalCh` tidak pernah ditutup.
5.  Goroutine `main` menunggu selamanya di `for result := range finalCh`.

**Solusinya** adalah menambahkan `defer close(out)` di dalam fungsi `worker`. Ini memastikan bahwa setiap kali `worker` selesai memproses semua data dari channel inputnya, ia akan menutup channel outputnya sendiri. Penutupan ini memberi sinyal ke `fanIn` bahwa pekerjaan telah selesai, yang memungkinkan seluruh pipeline berakhir dengan benar.

### Cara Menjalankan

Simpan kode di atas sebagai `concurrency_pipeline_example.go` dan jalankan dengan perintah:
```sh
go run concurrency_pipeline_example.go
```

```