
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
	// --- SETUP ---
	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	numWorkers := 3

	// --- PIPELINE START ---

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

	// --- PIPELINE END ---

	// Tampilkan hasilnya
	for result := range finalCh {
		fmt.Printf("Hasil akhir diterima: %d\n", result)
	}

	fmt.Println("Selesai.")
}
