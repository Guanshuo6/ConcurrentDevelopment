// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// Verify each philosopher acquires the correct pair in ascending order.
func TestForkOrder(t *testing.T) {
	for i := 0; i < 5; i++ {
		first, second := forkOrder(i, 5)
		a, b := i, i+1
		if i == 4 {
			a, b = 0, 4
		}
		if first != a || second != b {
			t.Fatalf("philosopher %d: got (%d, %d), want (%d, %d)", i, first, second, a, b)
		}
	}
}

// Stress concurrent fork acquisition and check exclusive ownership.
func TestConcurrentForks(t *testing.T) {
	const count, meals = 5, 1000
	forks := createForks(count)
	var owners [count]atomic.Int32
	var violations atomic.Int32
	var completed [count]int
	var wg sync.WaitGroup
	start, done := make(chan struct{}), make(chan struct{})
	wg.Add(count)
	for i := 0; i < count; i++ {
		go func(index int) {
			defer wg.Done()
			<-start
			first, second := forkOrder(index, count)
			for meal := 0; meal < meals; meal++ {
				getForks(index, forks)
				if owners[first].Add(1) != 1 {
					violations.Add(1)
				}
				if owners[second].Add(1) != 1 {
					violations.Add(1)
				}
				runtime.Gosched()
				if owners[second].Add(-1) != 0 {
					violations.Add(1)
				}
				if owners[first].Add(-1) != 0 {
					violations.Add(1)
				}
				putForks(index, forks)
				completed[index]++
			}
		}(i)
	}
	close(start)
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("possible deadlock: workers did not finish")
	}
	if violations.Load() != 0 {
		t.Fatal("fork ownership was not exclusive")
	}
	for i := 0; i < count; i++ {
		if completed[i] != meals {
			t.Errorf("philosopher %d completed %d meals", i, completed[i])
		}
		if len(forks[i]) != 0 {
			t.Errorf("fork %d was not released", i)
		}
	}
}

// Verify that the actual worker function terminates and releases all forks.
func TestWorkersFinish(t *testing.T) {
	forks := createForks(5)
	var wg sync.WaitGroup
	wg.Add(5)
	for i := 0; i < 5; i++ {
		go doPhilStuff(i, &wg, forks, 2)
	}
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("workers did not finish")
	}
	for i := 0; i < 5; i++ {
		if len(forks[i]) != 0 {
			t.Errorf("fork %d was not released", i)
		}
	}
}
