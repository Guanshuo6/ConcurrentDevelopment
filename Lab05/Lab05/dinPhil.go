// Dining Philosophers - Lab Five
// Original template author: Joseph Kehoe
// Original creation date: 21 October 2024
// SPDX-License-Identifier: GPL-3.0-or-later
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
// This program is distributed WITHOUT ANY WARRANTY; without even the
// implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.
// See LICENSE and https://www.gnu.org/licenses/ for details.
package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

// Change 1: Shorten random delays to make the demonstration finish quickly.
// A philosopher thinks without holding any forks.
func think(index int) {
	time.Sleep(time.Duration(rand.IntN(50)) * time.Millisecond)
	fmt.Println("Phil:", index, "was thinking")
}

// A philosopher eats only while holding both forks.
func eat(index int) {
	time.Sleep(time.Duration(rand.IntN(50)) * time.Millisecond)
	fmt.Println("Phil:", index, "was eating")
}

// Change 2: Calculate a global resource order for the two adjacent forks.
// Always acquire the lower-numbered fork before the higher-numbered fork.
func forkOrder(index, count int) (int, int) {
	left, right := index, (index+1)%count
	if left > right {
		left, right = right, left
	}
	return left, right
}

// Change 3: Use resource ordering to eliminate circular waiting and deadlock.
// Sending to a full capacity-one channel blocks until the fork is released.
func getForks(index int, forks map[int]chan bool) {
	first, second := forkOrder(index, len(forks))
	forks[first] <- true
	forks[second] <- true
}

// Change 4: Release both forks in reverse acquisition order.
// Receiving removes the token and makes the fork available again.
func putForks(index int, forks map[int]chan bool) {
	first, second := forkOrder(index, len(forks))
	<-forks[second]
	<-forks[first]
}

// Change 5: Replace the infinite loop with a finite number of meals.
// Defer Done so the WaitGroup is notified when the worker returns.
func doPhilStuff(index int, wg *sync.WaitGroup, forks map[int]chan bool, meals int) {
	defer wg.Done()
	for meal := 0; meal < meals; meal++ {
		think(index)
		getForks(index, forks)
		eat(index)
		putForks(index, forks)
	}
}

// Change 6: Extract fork initialisation for reuse in automated tests.
// Each fork is a binary semaphore represented by a capacity-one channel.
// The map is fully populated before goroutines start and remains read-only.
func createForks(count int) map[int]chan bool {
	forks := make(map[int]chan bool, count)
	for k := 0; k < count; k++ {
		forks[k] = make(chan bool, 1)
	}
	return forks
}

func main() {
	var wg sync.WaitGroup
	philCount := 5
	meals := 3
	forks := createForks(philCount)
	// Change 7: Start five philosophers and wait for all meals to finish.
	wg.Add(philCount)
	for n := 0; n < philCount; n++ {
		go doPhilStuff(n, &wg, forks, meals)
	}
	wg.Wait()
	fmt.Println("All philosophers have finished eating.")
}
