Concurrent Development

Student name:Feng Guanshuo  Student number: C00278723

 Lab 01 – Basic Concurrency and Synchronisation

This lab introduces goroutines and WaitGroups in Go. Mutexes and atomic operations are used to protect a shared counter from data races. Buffered and unbuffered channels demonstrate semaphore-based concurrency control and signalling between goroutines.

 Lab 03 – Barrier and Rendezvous

This lab explores synchronisation between multiple goroutines. The barrier uses a mutex and a weighted semaphore to ensure that all ten goroutines complete Part A before starting Part B. The rendezvous example uses a channel and a coordinator to synchronise five goroutines, although its shared channel can allow premature progress.

 Lab 04 – Reusable Barrier

This lab extends the original barrier to support repeated use. The mutex-protected counter is replaced with an atomic counter, and two unbuffered channels coordinate arrivals and departures. Five goroutines reuse the barrier over three rounds to demonstrate synchronisation between stages.

 Lab 05 – Dining Philosophers

This lab simulates five philosophers competing for five shared forks using goroutines and buffered channels. Deadlock is prevented by requiring each philosopher to acquire the lower-numbered fork before the higher-numbered fork. Each philosopher completes three meals before the program terminates.

Lab 06 – Producer–Consumer

This lab implements a thread-safe bounded FIFO buffer in C++. Mutexes, counting semaphores and condition variables coordinate producers and consumers while protecting the shared queue. The demonstration uses 50 producers, 50 consumers and a buffer capacity of 20 to process 500 events.
