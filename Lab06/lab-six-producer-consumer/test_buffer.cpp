// SPDX-License-Identifier: GPL-3.0-or-later
#include "SafeBuffer.h"
#include <atomic>
#include <cassert>
#include <iostream>
#include <thread>
#include <vector>

// Change 10: Test FIFO ordering, semaphore timeout and concurrent delivery.
int main() {
    SafeBuffer<int> fifo(3);
    fifo.put(10); fifo.put(20); fifo.put(30);
    assert(fifo.get() == 10);
    assert(fifo.get() == 20);
    assert(fifo.get() == 30);
    Semaphore sem;
    assert(!sem.Wait(std::chrono::milliseconds(1)));
    sem.Signal();
    assert(sem.Wait(std::chrono::milliseconds(1)));

    const int workers = 8, loops = 200, total = workers * loops;
    for (unsigned capacity : {1u, 20u}) {
        SafeBuffer<int> buffer(capacity);
        std::vector<std::atomic<int>> seen(total);
        for (auto& value : seen) value.store(0);
        std::vector<std::thread> threads;
        for (int i = 0; i < workers; ++i) {
            threads.emplace_back([&, i] {
                for (int j = 0; j < loops; ++j) buffer.put(i * loops + j);
            });
            threads.emplace_back([&] {
                for (int j = 0; j < loops; ++j) {
                    int id = buffer.get();
                    assert(id >= 0 && id < total);
                    ++seen[id];
                }
            });
        }
        for (auto& t : threads) t.join();
        for (auto& value : seen) assert(value.load() == 1);
    }
    std::cout << "All buffer tests passed.\n";
}
