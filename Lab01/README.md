# Lab 01 – Basic Concurrency and Synchronisation

**Student name:** Feng Guanshuo  
**Student number:** C00278723  
**GitHub repository:** https://github.com/Guanshuo6/ConcurrentDevelopment/tree/main/Lab01

## Overview

This lab demonstrates four fundamental concurrency mechanisms in Go: atomic operations, mutexes, counting semaphores and channel-based signalling. Each example is an independent program using goroutines and a WaitGroup to coordinate task completion.

## Files

| File | Description |
| --- | --- |
| `atomic.go` | Uses an atomic counter shared by ten goroutines, each performing 1,000 increments. |
| `mutex.go` | Protects a shared counter with a mutex while ten goroutines perform 1,000 increments each. |
| `semaphore.go` | Runs twenty tasks with a buffered channel limiting access to five concurrent tasks. |
| `signalling.go` | Synchronises two goroutines using an unbuffered channel. |
| `Documentation.md` | Explains the implementation, concurrency concepts, validation and limitations. |

## Requirements

Go 1.22 or later is required because some examples use integer-range loops. No third-party libraries are required for these four programs.

## Running the examples

Open a terminal in the Lab01 directory and run each program separately:

```sh
go run atomic.go
go run mutex.go
go run semaphore.go
go run signalling.go
```

Each file declares its own `main()` function, so compiling the entire directory as a single package is not appropriate.

## Expected results

- Both counter examples finish with a value of `10000`.
- The semaphore example completes twenty tasks while permitting no more than five tasks to hold a permit at once.
- The signalling example prints both Part A messages before either Part B message.

The order of messages from concurrent workers may vary. These expected results can be checked by running the examples. The `-race` option can also be used with `go run` on supported platforms to detect data races during execution.

## Learning outcomes

The examples illustrate the difference between protecting shared state, limiting concurrency, coordinating communication and waiting for goroutines to finish. See `Documentation.md` for the detailed technical explanation.
