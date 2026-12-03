package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var wg sync.WaitGroup
	barrier := make(chan bool)

	doStuffOne := func() {
		defer wg.Done()
		fmt.Println("StuffOne - Part A")
		barrier <- true // Wait for the second goroutine to receive.
		fmt.Println("StuffOne - PartB")
	}
	doStuffTwo := func() {
		defer wg.Done()
		time.Sleep(5 * time.Second)
		fmt.Println("StuffTwo - Part A")
		<-barrier // Synchronise with the first goroutine.
		fmt.Println("StuffTwo - PartB")
	}
	wg.Add(2)
	go doStuffOne()
	go doStuffTwo()
	wg.Wait()
}
