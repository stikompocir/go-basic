package main

import (
	"fmt"
	"sync"
)


type SafeCounter struct {
	mu sync.Mutex
	data map[string]int
}

func NewSafeCounter() *SafeCounter {
	return &SafeCounter{
		data: make(map[string]int),
	}
}

func (s *SafeCounter) Inc(key string){
	s.mu.Lock()
	s.data[key]++
	s.mu.Unlock()
}

func (s *SafeCounter) Value(key string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.data[key]
}

func main() {
	counter := NewSafeCounter()
	var wg sync.WaitGroup

	numGoRountine := 1000
	wg.Add(numGoRountine)

	for i := 0; i < numGoRountine; i++ {
		go func (){
			counter.Inc("somekey")
			wg.Done()
		}()
	}
	wg.Wait()
	fmt.Printf("Hasil akhir: %d\n", counter.Value("somekey"))
}
