 Lab Four - Reusable Barrier
Student name: Feng Guanshuo Student number: C00278723 Git link:https://github.com/Guanshuo6/ConcurrentDevelopment/tree/main/Lab04
 Overview

This lab implements a reusable barrier in Go to synchronise multiple goroutines. The barrier ensures that all goroutines finish Part A before any goroutine starts Part B. The same barrier can be used repeatedly without creating a new barrier for each round.

The implementation is based on the supplied `barrierStruct.go` template and addresses the two tasks described in `barrier2.go` by Dr. Joseph Kehoe.

 Objectives

- Replace the mutex-protected counter with an atomic variable using `sync/atomic`.
- Convert the original single-use barrier into a reusable barrier.
- Test the barrier with multiple goroutines over multiple rounds.

 Implementation

The barrier uses an `atomic.Int64` counter and two unbuffered channels. No explicit mutex is used in the barrier.

1. Each goroutine atomically increments the counter when it enters the barrier.
2. The last arriving goroutine releases the other goroutines through the first channel (`theChan`).
3. Each goroutine atomically decrements the counter after passing the first gate.
4. When the counter reaches zero, the last departing goroutine releases the others through the second channel (`exitChan`).
5. The second gate ensures that all departures have been counted before any goroutine returns from the barrier. A fast goroutine can begin the next call while others are leaving the second gate, but that next call cannot finish until all participants have arrived.

The demonstration uses five goroutines and three rounds. Each round calls the same barrier twice: once between Part A and Part B, and once after Part B to synchronise the start of the next round. All participating goroutines must call the barrier the same number of times, in the same order. If a participant fails to arrive, the other goroutines will remain blocked.

 Requirements

- Go 1.22 or later
- No external dependencies

 How to Run

From the project directory:

```bash
go run .
```

Alternatively, run the source file directly:

```bash
go run barrierStruct.go
```

The output order within each part may vary because goroutines run concurrently. However, all five Part A messages in each round must appear before any Part B message in that round. All Part B messages must also appear before the next round starts. The program ends with:

```text
All rounds completed successfully.
```

 Testing

Run the automated tests with the race detector:

```bash
go test -race -count=10 -timeout=30s ./...
```

The tests exercise the barrier for 100 rounds with 1, 2, 5 and 10 goroutines. They check the ordering of Part A and Part B, the separation of consecutive rounds, and the final counter value. The race detector checks for data races during the test runs. Race detection requires a supported platform and a C compiler with cgo enabled. To run without the race detector, use `go test ./...`.

Files

- `barrierStruct.go` - Reusable barrier implementation and demonstration, with English comments explaining the changes.
- `barrierStruct_test.go` - Automated tests for repeated barrier use.
- `go.mod` - Go module configuration.
- `README.md` - Project documentation.

Conclusion

The original barrier has been extended into a reusable two-gate barrier using atomic counter operations and unbuffered channels. This allows goroutines to synchronise repeatedly without using an explicit mutex or mixing the arrival and departure phases of consecutive barrier calls.
