# Go Concurrency Lab — Technical Documentation

## 1. Introduction

The purpose of this lab is to demonstrate how Go coordinates concurrent tasks. Goroutines allow functions to execute concurrently, but shared data and task ordering must be managed correctly. The five supplied examples explore atomic operations, mutual exclusion, counting semaphores, weighted semaphores and channel-based signalling.

The incomplete semaphore example was completed using its original buffered-channel approach. The other examples retain their original purpose and workload, with minor formatting and shared-state improvements where appropriate. Each program is placed in its own directory so that its `main` function can be compiled independently.

## 2. Atomic operations — `atomic/atomic.go`

Ten goroutines each increment a shared counter 1,000 times. The expected final result is 10 × 1,000 = 10,000. A normal increment on a shared integer is not automatically safe under concurrent access because it involves reading, modifying and writing the value.

The program uses `atomic.Int64` and `total.Add(1)` to perform atomic increments. The `sync.WaitGroup` is initialised before starting the goroutines, and each worker calls `Done()` through `defer`. The main goroutine calls `Wait()` before reading the result with `total.Load()`.

Atomic operations are suitable for simple independent counter updates. They do not automatically protect a sequence of operations across several variables.

Observed final output: `10000`.

## 3. Mutual exclusion — `mutex/mutex.go`

The mutex example performs the same workload as the atomic example but uses `sync.Mutex`. Before accessing the counter, each goroutine acquires the shared lock. After the increment, the lock is released.

```go
theLock.Lock()
*total = *total + 1
theLock.Unlock()
```

Only one goroutine can hold this mutex at a time. The counter, mutex and wait group are local to `main` and passed by pointer to each worker. This avoids unnecessary global variables and ensures that all workers use the same lock.

A mutex can protect a larger critical section, including multiple related operations. All accesses to the shared state during concurrent execution must follow the same locking protocol.

Observed final output: `10000`.

## 4. Custom counting semaphore — `semaphore/semaphore.go`

### 4.1 Objective and implementation

The supplied file contained an unfinished function declaration and comments requesting a structure with a channel and three operations: initialization, acquisition and release. The completed program defines a `Semaphore` with a buffered `chan struct{}`.

| Method | Behaviour |
| --- | --- |
| `Init(maxGoroutines int)` | Creates a channel with the given positive capacity; rejects non-positive capacity. Call once before concurrent use. |
| `Acquire()` | Sends an empty value into the channel. Blocks when the channel is full. |
| `Release()` | Receives one value from the channel, freeing a permit. Call once after each successful acquisition. |

The main function initialises the semaphore with five permits and starts 20 goroutines. Each goroutine acquires a permit before starting its simulated task, sleeps for two seconds and releases the permit using `defer`. The wait group ensures that the main function does not exit before all tasks are complete.

```go
sem.Acquire()
defer sem.Release()
fmt.Printf("Running task %d\n", i)
time.Sleep(2 * time.Second)
```

### 4.2 Concurrency limit

A buffered channel with capacity five can hold at most five permit tokens. The sixth acquisition must wait until a running task releases a permit. The program can create all 20 goroutines, but at most five can execute the section between acquisition and release at the same time.

With two seconds per task, the ideal workload duration is about eight seconds (four groups of five). Actual scheduling and duration may vary. There is no guarantee that tasks will start in numeric order or in strict batches.

### 4.3 Validation

`TestSemaphoreLimitsConcurrency` launches 20 short tasks and measures active and peak concurrency using atomic counters. It verifies that no more than five tasks are active and that all tasks finish. `TestSemaphoreBlocksUntilRelease` fills a one-permit semaphore, checks that a second acquisition cannot complete while the permit is occupied, then checks that it can finish after release.

Both tests passed, including with the race detector enabled.

## 5. Weighted semaphore and worker example — `sem-ex/sem-ex.go`

This supplied example uses the existing `golang.org/x/sync/semaphore` library instead of implementing a semaphore from scratch. `runtime.GOMAXPROCS(0)` determines the worker limit. The program creates a weighted semaphore and an output slice containing 64 elements.

Before launching each worker, `Acquire(ctx, 1)` obtains a permit. Each worker calculates the Collatz step count for one integer and writes the result to its own slice position. `defer sem.Release(1)` returns the permit. At the end, acquiring all permits waits for outstanding workers to finish before the output is printed.

The Collatz calculation divides even integers by two and transforms odd integers using `3*n + 1`, until reaching one. For example, 3 follows the sequence 3 → 10 → 5 → 16 → 8 → 4 → 2 → 1, requiring seven steps. The supplied function also checks invalid inputs and integer overflow.

The program successfully printed 64 results. Selected step counts were checked using automated tests, including 1 → 0 steps, 3 → 7 steps and 27 → 111 steps. The example's existing dependency is bundled in `vendor/` with its original licence and patent notice; the library itself is not a custom lab implementation.

## 6. Channel signalling — `signalling/signalling.go`

This example uses an unbuffered `chan bool` called `barrier` to coordinate two goroutines. The first prints Part A and sends a signal. The second waits for five seconds, prints Part A and receives that signal.

An unbuffered channel send cannot complete until a receiver participates. Therefore, both Part A messages appear before either Part B message. Once the communication has occurred, both goroutines can continue and the two Part B messages may appear in either order. The wait group prevents premature program termination.

One observed output was:

```text
StuffOne - Part A
StuffTwo - Part A
StuffTwo - PartB
StuffOne - PartB
```

## 7. Comparison of synchronisation mechanisms

| Mechanism | Main purpose | Use in this lab |
| --- | --- | --- |
| Atomic | Perform indivisible operations on a value | Increment a counter safely |
| Mutex | Protect a critical section from concurrent access | Allow only one counter update at a time |
| Counting semaphore | Limit concurrent access to a resource | Allow at most five active tasks |
| Weighted semaphore | Limit the total weight of active operations | Control the number of Collatz workers |
| Channel signalling | Coordinate the order of events | Synchronise the two Part A/Part B sequences |
| WaitGroup | Wait for a collection of goroutines to finish | Prevent early termination in four examples |

A wait group tracks completion, rather than protecting shared data or limiting concurrency. The weighted semaphore example waits by acquiring all permits instead.

## 8. Test results

Environment: Go 1.23.2, Linux/amd64. The module requires Go 1.22 or later. All five programs were run independently from the module root.

| Check | Observed result |
| --- | --- |
| `go run ./atomic` | Final counter: 10000 |
| `go run ./mutex` | Final counter: 10000 |
| `go run ./semaphore` | All 20 task IDs printed; program exited successfully |
| `go run ./sem-ex` | Printed 64 Collatz step counts |
| `go run ./signalling` | Both Part A messages preceded the Part B messages |
| `go test -race ./...` | Passed; tests exist in `semaphore` and `sem-ex` |

The race-enabled test command checks the automated test execution paths; packages without test files are compiled but their `main` functions are not exercised by that command. Output order for concurrent tasks is intentionally not asserted where the program does not guarantee it.

## 9. Conclusion

The lab illustrates different synchronisation techniques for different concurrency problems. Atomic operations and mutexes protect shared values, semaphores limit access to shared resources, channels coordinate events, and wait groups track task completion. Completing the custom semaphore provides a direct demonstration of how a buffered Go channel can be used to manage a limited number of concurrent operations.

## 10. References and source notes

- Supplied lab files: `atomic(1).go`, `mutex(1).go`, `semaphore(1).go`, `sem-ex.go`, `signalling(1).go`.
- Go standard library packages used: `sync`, `sync/atomic`, `time`, `context` and `runtime`.
- External package used by the supplied weighted semaphore example: `golang.org/x/sync/semaphore` (v0.7.0; vendored from the local Go toolchain).

This documentation is based on the provided source examples and the completed project. No separate assignment rubric was supplied.
