package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"sync/atomic" // Change 1: Use atomic operations instead of a mutex.
	"time"
)

// barrier synchronises a fixed number of goroutines over multiple rounds.
type barrier struct {
	theChan  chan bool    // First gate: waits for all goroutines to arrive.
	exitChan chan bool    // Change 2: Add a second gate to finish each round safely.
	total    int64        // Number of participating goroutines.
	count    atomic.Int64 // Change 3: Replace the mutex-protected counter.
}

// createBarrier creates and initialises a reusable barrier.
func createBarrier(N int) *barrier {
	// Change 4: Validate the size and initialise both unbuffered channels.
	if N <= 0 {
		panic("barrier size must be positive")
	}
	// Return a pointer to avoid copying the atomic counter after use.
	return &barrier{
		theChan:  make(chan bool),
		exitChan: make(chan bool),
		total:    int64(N),
	}
}

// wait blocks until all participating goroutines reach the barrier.
func (b *barrier) wait() {
	// Change 5: Atomically count arrivals without using a mutex.
	if b.count.Add(1) == b.total {
		// The last arrival releases all other goroutines from the first gate.
		for i := int64(1); i < b.total; i++ {
			b.theChan <- true
		}
	} else {
		// Other goroutines wait until the last one arrives.
		<-b.theChan
	}

	// Change 6: Atomically count departures to reset the barrier.
	if b.count.Add(-1) == 0 {
		// The last departure releases everyone from the second gate.
		// All departures are counted before the next barrier call can begin.
		for i := int64(1); i < b.total; i++ {
			b.exitChan <- true
		}
	} else {
		// Wait until the counter has been reset to zero.
		<-b.exitChan
	}
}

func WorkWithRendezvous(wg *sync.WaitGroup, Num int, theBarrier *barrier, rounds int) {
	// Change 7: Mark this goroutine as done only after all rounds finish.
	defer wg.Done()

	// Change 8: Repeat the work using the same barrier in every round.
	for round := 1; round <= rounds; round++ {
		// Use a short random delay to simulate different work durations.
		time.Sleep(time.Duration(rand.IntN(401)) * time.Millisecond)
		fmt.Printf("Round %d - Part A: Goroutine %d\n", round, Num)

		// All goroutines must complete Part A before any starts Part B.
		theBarrier.wait()
		fmt.Printf("Round %d - Part B: Goroutine %d\n", round, Num)

		// Change 9: Synchronise again before starting the next round.
		theBarrier.wait()
	}
}

func main() {
	var wg sync.WaitGroup
	threadCount := 5
	rounds := 3

	// Change 10: Create one barrier and share it across all goroutines and rounds.
	theBarrier := createBarrier(threadCount)
	wg.Add(threadCount)
	for N := 0; N < threadCount; N++ {
		go WorkWithRendezvous(&wg, N, theBarrier, rounds)
	}

	// Wait for every goroutine to finish before exiting the program.
	wg.Wait()
	fmt.Println("All rounds completed successfully.")
}
