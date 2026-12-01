# Lab 05 – Technical Documentation

**Student name:** Feng Guanshuo  
**Student number:** C00278723  
**GitHub repository:** https://github.com/Guanshuo6/ConcurrentDevelopment

## Objective

This lab models the Dining Philosophers problem and removes the circular-wait deadlock that can occur when multiple workers compete for shared resources. Five philosophers share five forks, and each philosopher must hold both adjacent forks before eating.

## Design and implementation

In `dinPhil.go`, `createForks()` creates a map containing five capacity-one Boolean channels. Each channel acts as a binary semaphore representing a fork. Sending a token acquires the fork; a send blocks if the channel is full. Receiving the token releases the fork. The map is fully populated before workers start and is not modified during execution.

The original template acquires forks in circular order. If every philosopher acquires one fork and waits for the next, none can proceed. The revised `forkOrder()` function calculates the two adjacent fork indices and sorts them into ascending order. `getForks()` always acquires the lower-numbered fork before the higher-numbered fork. In particular, philosopher 4 acquires fork 0 before fork 4. A cycle of strictly increasing resource indices is impossible, so the circular-wait condition is removed. `putForks()` releases the forks in reverse order.

`doPhilStuff()` performs three thinking and eating cycles in the demonstration, acquiring and releasing both forks each time. The infinite loop in the template is replaced by a finite loop, with `defer wg.Done()` ensuring completion is reported when each worker returns. The short random delays simulate different execution orders.

## Validation and expected results

```sh
go run dinPhil.go
go test -race -count=10
```

The expected demonstration output contains 15 thinking and 15 eating messages before normal termination. The automated tests verify fork ordering, exclusive ownership, completion of 1,000 acquisition cycles per philosopher in a stress test, and release of all forks. A five-second timeout detects possible blocking in the worker and stress tests. The race detector can identify data races during execution; these commands describe validation procedures rather than new test results.

## Limitations

Resource ordering prevents circular-wait deadlock, but does not guarantee fairness or bounded waiting for every philosopher in an indefinitely running simulation. The implementation assumes a valid group of at least two philosophers with contiguous fork indices. Finite meal counts make the demonstration and testing easier.
