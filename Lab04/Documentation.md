# Lab 04 – Technical Documentation

**Student name:** Feng Guanshuo  
**Student number:** C00278723  
**GitHub repository:** https://github.com/Guanshuo6/ConcurrentDevelopment

## Objective

The purpose of this lab is to convert a single-use barrier into a reusable synchronisation mechanism. The original mutex-protected arrival count is replaced by an atomic counter, allowing a fixed group of goroutines to synchronise repeatedly.

## Design and implementation

The `barrier` structure in `barrierStruct.go` contains the participant count (`total`), an `atomic.Int64` counter (`count`) and two unbuffered channels (`theChan` and `exitChan`). `createBarrier()` validates the participant count and returns a pointer to the initialised barrier so the atomic counter is not copied after use.

The `wait()` method operates in two phases:

1. Arrival: each participant calls `count.Add(1)`. Workers arriving before the final participant receive from `theChan`. The final participant sends one signal to each of the other workers.
2. Departure: each participant calls `count.Add(-1)` after passing the first gate. The worker that reduces the count to zero sends release signals through `exitChan`; the other workers wait for those signals before returning.

The departure gate ensures the counter is reset before any participant can start its next barrier call. A fast worker may begin the next call while previous release signals are still being delivered, but the next arrival gate cannot open until every participant has entered it.

`WorkWithRendezvous()` repeats Part A and Part B for three rounds across five goroutines. A barrier call separates the two parts, and another separates consecutive rounds. `defer wg.Done()` records worker completion.

## Validation and expected results

```sh
go run barrierStruct.go
go test -v barrierStruct.go barrierStruct_test.go
go test -race -count=10 -timeout=30s barrierStruct.go barrierStruct_test.go
```

The expected demonstration output contains 30 stage messages in the required order and ends with `All rounds completed successfully.` The automated test covers groups of 1, 2, 5 and 10 participants over 100 rounds, checking stage ordering, round separation and a final counter value of zero. The race detector checks for data races during execution. Tests are described here as validation procedures rather than new execution results.

The explicit file list excludes the original `barrier2.go` if it is still present, because that file defines a separate `main()` function. The race detector requires a supported platform and C toolchain.

## Limitations

Every participant must reach the same barrier calls in the same order. A missing participant can block the others indefinitely. The implementation uses atomic counting and blocking channels; it is not a non-blocking algorithm and has no cancellation or timeout mechanism.
