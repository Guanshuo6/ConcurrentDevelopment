# Go Concurrency Lab

Student ID:    C00278723
Student Name: Feng Guanshuo
Git Repository Link: https://github.com/Guanshuo6/ConcurrentDevelopment/blob/main/lab02(essentials%20lab)/go-concurrency-lab/go-concurrency-lab

## Overview

This lab demonstrates concurrency and synchronisation in Go using goroutines, atomic operations, mutexes, semaphores, channels and wait groups. It includes five runnable examples and a completed channel-based semaphore implementation.

## Requirements

- Go 1.22 or later (tested with Go 1.23.2).
- A terminal or an IDE with Go support.
- The external semaphore dependency (`golang.org/x/sync` v0.7.0) is included in `vendor/`, so the project can be built without downloading it.

## Project structure

| Path | Description |
| --- | --- |
| `atomic/atomic.go` | Atomic shared counter |
| `mutex/mutex.go` | Shared counter protected by a mutex |
| `semaphore/semaphore.go` | Custom semaphore with `Init`, `Acquire` and `Release` |
| `semaphore/semaphore_test.go` | Semaphore concurrency and blocking tests |
| `sem-ex/sem-ex.go` | Weighted semaphore and Collatz worker example |
| `sem-ex/sem-ex_test.go` | Collatz calculation tests |
| `signalling/signalling.go` | Synchronisation with an unbuffered channel |
| `DOCUMENTATION.md` | Technical explanation, changes and testing |
| `go.mod`, `vendor/` | Module configuration and bundled dependency |

## How to run

Open a terminal in the project root (the folder containing `go.mod`). Run each example separately because each has its own `main` function.

```bash
go run ./atomic
go run ./mutex
go run ./semaphore
go run ./sem-ex
go run ./signalling
```

## Expected results

| Example | Expected behaviour |
| --- | --- |
| Atomic | Prints the final counter value `10000`. |
| Mutex | Prints the final counter value `10000`. |
| Semaphore | Runs 20 tasks, with at most 5 inside the protected section at a time; approximately 8 seconds total under normal conditions. |
| Weighted semaphore | Prints 64 Collatz step counts, in input order. |
| Signalling | Both Part A messages precede either Part B message; the order of the Part B messages can vary. |

Task execution order is not guaranteed by the Go scheduler.

## Testing

```bash
go test ./...
go test -race ./...
```

The automated tests check the custom semaphore's capacity and blocking behaviour and selected Collatz step counts. The five executable examples were also run successfully. The race-enabled automated tests passed on Go 1.23.2 (Linux/amd64).

See [DOCUMENTATION.md](DOCUMENTATION.md) for further details.
