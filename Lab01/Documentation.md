# Lab 01 – Technical Documentation

**Student name:** Feng Guanshuo  
**Student number:** C00278723  
**GitHub repository:** https://github.com/Guanshuo6/ConcurrentDevelopment

## Objective

This lab introduces the basic concurrency and synchronisation mechanisms in Go. Four independent programs demonstrate atomic operations, mutexes, counting semaphores and signalling. Each program uses goroutines and a `sync.WaitGroup` to coordinate completion.

## Design and implementation

- `atomic.go`: ten goroutines each call `addsAtomic()` to increment the same `atomic.Int64` counter 1,000 times. `Add(1)` performs an atomic read-modify-write operation, preventing lost updates. The final value is read with `Load()` after `wg.Wait()`.
- `mutex.go`: ten goroutines each call `adds()` 1,000 times. The shared `total++` operation is placed inside a critical section protected by a common `sync.Mutex`. Only one goroutine can modify the counter while holding the lock.
- `semaphore.go`: a buffered `chan struct{}` with capacity five acts as a counting semaphore. Twenty goroutines are launched, but each must send a token before entering its work section. A deferred receive releases the token when the task finishes. No more than five tasks can hold a permit simultaneously.
- `signalling.go`: an unbuffered `chan bool` synchronises two goroutines. The first sends a signal after its Part A and blocks until the second receives it after a five-second delay and its own Part A. Both can then continue to Part B.

## Validation

Run each file separately because each defines its own `main()` function:

```sh
go run atomic.go
go run mutex.go
go run semaphore.go
go run signalling.go
```

Both counter programs should print a final value of `10000`. The semaphore should complete all twenty tasks while limiting concurrent work to five permits. Both Part A messages should precede the Part B messages in the signalling example. These are expected results from source inspection, not newly recorded test results.

## Limitations and learning outcomes

Atomic operations are suitable for individual counter updates; a mutex can protect a larger critical section. A semaphore limits access to resources, whereas a channel can also provide direct synchronisation. The semaphore example declares an unused structure; the working implementation uses the local buffered channel. WaitGroups wait for completion but do not by themselves protect shared data.
