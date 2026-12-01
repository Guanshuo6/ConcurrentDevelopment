# Lab 06 – Technical Documentation

**Student name:** Feng Guanshuo  
**Student number:** C00278723  
**GitHub repository:** https://github.com/Guanshuo6/ConcurrentDevelopment

## Objective

This lab implements the Producer–Consumer problem in C++11 using a bounded, thread-safe FIFO queue. Producers generate events and consumers remove and process them without overflowing the buffer or accessing an empty queue.

## Design and implementation

`Event.h` defines an event with a unique integer identifier. Its `consume()` method serialises console output using a mutex. In `main.cpp`, an `EventBuffer` is defined as `SafeBuffer<std::shared_ptr<Event>>`, allowing workers to share the buffer and manage event lifetimes through smart pointers. Fifty producers each create ten events; fifty consumers each process ten events. All threads are joined before the final atomic consumption count is printed.

`SafeBuffer.h` defines a generic FIFO queue protected by a mutex and two counting semaphores. `freeSlots_` begins at the buffer capacity (20), while `availableItems_` begins at zero.

- `put()` waits for a free slot, locks the queue using `std::lock_guard`, inserts an item and signals that an item is available. If insertion throws, the reserved slot is returned.
- `get()` waits for an available item, locks the queue, removes its front element and signals that a slot is free. The element type must support non-throwing move construction.

Semaphore waits occur before acquiring the queue mutex. This prevents a worker from holding the queue lock while waiting for another worker to change the queue. `Semaphore.cpp` uses a mutex and condition variable to block on a positive permit count. The predicate is rechecked after wake-ups, and `Signal()` increments the count and notifies one waiting thread. The timed `Wait()` template is defined in `Semaphore.h`.

## Validation and expected results

```sh
make
./producer_consumer
make test
```

The expected output contains all 500 unique event IDs (0–499) exactly once, ending with `Total consumed: 500 / 500`. The buffer tests check FIFO ordering, semaphore timeout behaviour and exactly-once delivery of 1,600 items at each tested capacity (1 and 20). These are validation criteria; no new execution or ThreadSanitizer results are claimed.

On Windows with MinGW-w64 GCC available in PowerShell, the equivalent commands are:

```powershell
g++ -std=c++11 -pthread main.cpp Semaphore.cpp -o producer_consumer.exe
.\producer_consumer.exe
g++ -std=c++11 -pthread test_buffer.cpp Semaphore.cpp -o test_buffer.exe
.\test_buffer.exe
```

## Limitations

Termination relies on balanced production and consumption counts. Unequal workloads would require a shutdown protocol. Waiting threads are not guaranteed FIFO scheduling. Events are removed in FIFO order, but their printed processing order can differ because consumption occurs outside the queue lock.
