package main

import (
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
)

// Test that the same barrier works across many consecutive rounds.
func TestReusableBarrier(t *testing.T) {
	for _, n := range []int{1, 2, 5, 10} {
		t.Run(fmt.Sprintf("%d_goroutines", n), func(t *testing.T) {
			const rounds = 100
			b := createBarrier(n)
			var wg sync.WaitGroup
			var partA, partB [rounds]atomic.Int64
			wg.Add(n)

			for id := 0; id < n; id++ {
				go func(id int) {
					defer wg.Done()
					for round := 0; round < rounds; round++ {
						// Vary scheduling to exercise different arrival orders.
						if (id+round)%2 == 0 {
							runtime.Gosched()
						}
						if round > 0 && partB[round-1].Load() != int64(n) {
							t.Errorf("round %d began before the previous round finished", round+1)
						}
						partA[round].Add(1)
						b.wait()
						if partA[round].Load() != int64(n) {
							t.Errorf("round %d: Part B started before all Part A work finished", round+1)
						}
						partB[round].Add(1)
						b.wait()
					}
				}(id)
			}
			wg.Wait()

			// The arrival counter must be reset after the final barrier call.
			if got := b.count.Load(); got != 0 {
				t.Errorf("final barrier count = %d, want 0", got)
			}
		})
	}
}
