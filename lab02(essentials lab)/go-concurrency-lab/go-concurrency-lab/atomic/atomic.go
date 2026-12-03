package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// Each goroutine increments the shared counter using atomic operations.
func addsAtomic(n int, total *atomic.Int64, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 0; i < n; i++ {
		total.Add(1)
	}
}

func main() {
	var total atomic.Int64
	var wg sync.WaitGroup

	wg.Add(10)
	for i := range 10 {
		fmt.Println("go Routine", i)
		go addsAtomic(1000, &total, &wg)
	}
	wg.Wait()
	fmt.Println(total.Load())
}
