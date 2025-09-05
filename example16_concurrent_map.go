package main

import (
	"fmt"
	"sync"
)

// SafeCounter adalah struct yang aman untuk diakses secara konkuren.
// Ia membungkus sebuah map dan sebuah Mutex.
type SafeCounter struct {
	mu   sync.Mutex
	data map[string]int
}

// NewSafeCounter adalah constructor untuk SafeCounter.
func NewSafeCounter() *SafeCounter {
	return &SafeCounter{
		data: make(map[string]int),
	}
}

// Inc adalah method untuk menambah nilai di map secara aman.
func (c *SafeCounter) Inc(key string) {
	// Kunci mutex sebelum mengakses map. 
	// Jika ada goroutine lain yang mencoba lock, ia akan menunggu di sini.
	c.mu.Lock()
	// Setelah lock didapat, kita bisa dengan aman memodifikasi map.
	c.data[key]++
	// Lepaskan kunci setelah selesai. Ini WAJIB dilakukan.
	c.mu.Unlock()
}

// Value adalah method untuk mengambil nilai dari map secara aman.
func (c *SafeCounter) Value(key string) int {
	c.mu.Lock()
	// Defer memastikan Unlock akan dipanggil tepat sebelum fungsi ini selesai,
	// tidak peduli bagaimana fungsi ini berakhir. Ini adalah praktik yang sangat baik.
	defer c.mu.Unlock()
	return c.data[key]
}

func main() {
	// Kita buat instance dari counter aman kita.
	counter := NewSafeCounter()
	// WaitGroup digunakan untuk menunggu semua goroutine selesai.
	var wg sync.WaitGroup

	// Kita akan menjalankan 1000 goroutine secara bersamaan.
	numGoroutines := 1000
	wg.Add(numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func() {
			// Setiap goroutine akan menambah kunci "somekey" sebanyak satu kali.
			counter.Inc("somekey")
			wg.Done() // Memberitahu WaitGroup bahwa goroutine ini selesai.
		}()
	}

	// Tunggu sampai semua goroutine memanggil Done().
	wg.Wait()

	// Jika map tidak thread-safe, hasil akhirnya kemungkinan besar tidak akan 1000
	// dan program bisa saja crash. Dengan mutex, hasilnya dijamin benar.
	fmt.Printf("Hasil akhir: %d\n", counter.Value("somekey"))
}
