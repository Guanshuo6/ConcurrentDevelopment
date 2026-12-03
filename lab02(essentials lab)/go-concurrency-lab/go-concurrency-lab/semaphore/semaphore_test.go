package main

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestSemaphoreLimitsConcurrency(t *testing.T) {
	const capacity = 5
	var sem Semaphore
	sem.Init(capacity)
	var active, peak, finished atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem.Acquire()
			defer sem.Release()
			current := active.Add(1)
			for previous := peak.Load(); current > previous; previous = peak.Load() {
				if peak.CompareAndSwap(previous, current) {
					break
				}
			}
			time.Sleep(time.Millisecond)
			active.Add(-1)
			finished.Add(1)
		}()
	}
	wg.Wait()
	if peak.Load() > capacity || finished.Load() != 20 || active.Load() != 0 {
		t.Fatalf("peak=%d, finished=%d, active=%d", peak.Load(), finished.Load(), active.Load())
	}
}

func TestSemaphoreBlocksUntilRelease(t *testing.T) {
	var sem Semaphore
	sem.Init(1)
	sem.Acquire()
	acquired := make(chan struct{})
	go func() {
		sem.Acquire()
		close(acquired)
		sem.Release()
	}()
	select {
	case <-acquired:
		t.Fatal("acquired while the only permit was in use")
	case <-time.After(20 * time.Millisecond):
	}
	sem.Release()
	select {
	case <-acquired:
	case <-time.After(time.Second):
		t.Fatal("acquire did not resume after release")
	}
}
