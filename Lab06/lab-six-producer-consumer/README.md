# Lab 6 – Producer–Consumer Problem
Githublink : https://github.com/Guanshuo6/ConcurrentDevelopment/tree/main/Lab06/lab-six-producer-consumer
Student name : Feng Guanshuo
Student number : C00278723
## Overview
This C++11 project implements a bounded, thread-safe FIFO buffer for the producer–consumer problem. It completes the supplied course template. The demonstration uses 100 threads (50 producers and 50 consumers), a buffer with capacity 20, and 10 events per producer. All 500 events are consumed before the program exits.

## Authors and licence
The original course template identifies Joseph as the author in `Event.h` and `SafeBuffer.h`. This version completes the template and preserves those notices. The project is distributed under the GNU General Public License, version 3 or later (GPL-3.0-or-later). See `LICENSE` for the full licence text.

## Synchronisation
- `freeSlots` starts at the buffer capacity and prevents producers from overflowing the queue.
- `availableItems` starts at zero and prevents consumers from reading an empty queue.
- A mutex protects FIFO queue operations. Semaphore waits take place outside the queue mutex to avoid circular waiting.
- Each producer creates unique IDs; all consumers process the same number of events. Threads are joined before the program terminates.
- The ordering of printed messages can vary because processing occurs outside the queue lock.

## Requirements and installation
Use a C++11-compatible compiler with thread support and GNU Make, such as GCC on Linux or Clang on macOS. No third-party libraries are required. On Windows, WSL or a compatible GCC toolchain can be used. Open a terminal in the project directory and run:

```sh
make
./producer_consumer
make test
```

Without Make, the demonstration can be compiled using `g++ -std=c++11 -Wall -Wextra -pthread main.cpp Semaphore.cpp -o producer_consumer`.

The final output line should be `Total consumed: 500 / 500`. Individual event messages may appear in a different order each run. The test checks FIFO ordering, semaphore timeouts, and exactly-once delivery under concurrent workloads at capacities 1 and 20.

## File descriptions
| File | Purpose |
| --- | --- |
| `main.cpp` | Producer and consumer functions and thread management |
| `Event.h` | Event ID and consumption behaviour |
| `SafeBuffer.h` | Generic bounded thread-safe FIFO buffer |
| `Semaphore.h`, `Semaphore.cpp` | Counting semaphore implementation |
| `test_buffer.cpp` | Automated buffer and semaphore tests |
| `Makefile` | Build, test and clean commands |
| `.gitignore` | Excludes generated executables and objects |
| `LICENSE` | Full GPL version 3 licence |
| `README.md` | Project documentation |

## TODO and limitations
The core demonstration and tests are implemented. Potential future improvements include supporting unequal producer and consumer workloads through a shutdown protocol, configurable thread counts and buffer sizes, and explicit fairness guarantees. The current semaphores do not guarantee FIFO scheduling of waiting threads. The program assumes normal thread creation and execution, and the buffer requires a non-throwing move constructor for its element type.
