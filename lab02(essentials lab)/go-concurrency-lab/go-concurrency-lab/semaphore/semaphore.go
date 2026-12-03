package main

import (
	"fmt"
	"sync"
	"time"
)

// Semaphore limits the number of tasks that may enter a section at once.
type Semaphore struct {
	theCounter chan struct{}
}

// Init creates a buffered channel with the requested number of permits.
// Call Init once, before sharing the semaphore with any goroutines.
func (sem *Semaphore) Init(maxGoroutines int) {
	if maxGoroutines <= 0 {
		panic("semaphore capacity must be positive")
	}
	sem.theCounter = make(chan struct{}, maxGoroutines)
}

// Acquire takes a permit, blocking if all permits are in use.
func (sem *Semaphore) Acquire() {
	sem.theCounter <- struct{}{}
}

// Release returns a permit after a successful Acquire.
func (sem *Semaphore) Release() {
	<-sem.theCounter
}

func main() {
	const maxGoroutines = 5
	var sem Semaphore
	sem.Init(maxGoroutines)

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			sem.Acquire()
			defer sem.Release()

			fmt.Printf("Running task %d\n", i)
			time.Sleep(2 * time.Second)
		}(i)
	}
	wg.Wait()
}
