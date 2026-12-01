# Lab 03 – Technical Documentation

**Student name:** Feng Guanshuo  
**Student number:** C00278723  
**GitHub repository:** https://github.com/Guanshuo6/ConcurrentDevelopment

## Objective

This lab explores barriers and rendezvous as synchronisation patterns in Go. The intended behaviour is that every worker completes Part A before any worker starts Part B. The two examples use different approaches to coordinating arrival and release.

## Design and implementation

### Barrier (`barrier.go`)

The `main()` function creates ten goroutines, a shared mutex, a WaitGroup and a weighted semaphore from `golang.org/x/sync/semaphore`. Initially, all ten semaphore permits are acquired, closing the barrier.

Each `doStuff()` worker prints Part A and increments the shared `arrived` counter while holding the mutex. The last arriving worker releases all ten semaphore permits. After unlocking the mutex, each worker acquires and releases one permit before printing Part B. Blocking acquisition occurs outside the critical section so other workers can update the arrival counter. The WaitGroup waits for all ten workers to return.

### Rendezvous (`rendezvous.go`)

Five workers sleep for random periods between zero and four seconds before printing Part A. Each worker sends an arrival signal to a buffered Boolean channel and then receives a signal intended to release it. A coordinator attempts to collect five arrivals and send five release signals. A WaitGroup tracks worker completion.

## Validation

With Go 1.22 or later and the weighted semaphore dependency available, run the examples individually:

```sh
go run barrier.go
go run rendezvous.go
```

The barrier should print ten Part A messages before any Part B message. The intended rendezvous behaviour is five Part A messages followed by five Part B messages. Check both ordering and program termination across repeated runs. These are validation criteria; no new execution results are claimed for this lab.

## Known limitations

The barrier is single-use because `arrived` is never reset. The rendezvous shares one buffered channel for arrivals and release signals, so a worker can consume its own arrival signal or another worker's signal before the coordinator collects it. This can cause premature progress or blocking. Separate arrival and release channels, or a release channel closed by the coordinator after all arrivals, would avoid mixing the two signal types. The supplied source has not been modified here.
