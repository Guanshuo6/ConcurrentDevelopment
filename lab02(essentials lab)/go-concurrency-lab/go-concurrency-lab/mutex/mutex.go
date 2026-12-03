package main

import (
	"fmt"
	"sync"
)

// Protect the shared counter with the same mutex in every goroutine.
func adds(n int, total *int64, theLock *sync.Mutex, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 0; i < n; i++ {
		theLock.Lock()
		*total = *total + 1
		theLock.Unlock()
	}
}

func main() {
	var total int64
	var theLock sync.Mutex
	var wg sync.WaitGroup

	wg.Add(10)
	for i := range 10 {
		fmt.Println(i)
		go adds(1000, &total, &theLock, &wg)
	}
	wg.Wait()
	fmt.Println(total)
}
