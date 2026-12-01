// Producer-Consumer Lab 6, adapted from the supplied course template.
// SPDX-License-Identifier: GPL-3.0-or-later
#include "SafeBuffer.h"
#include "Event.h"
#include <iostream>
#include <memory>
#include <thread>
#include <vector>
#include <atomic>

static const int num_threads = 100;
const int size = 20;
const int numLoops = 10;
using EventBuffer = SafeBuffer<std::shared_ptr<Event>>;

// Change 6: Correct shared_ptr syntax and use -> to access the buffer.
// Give each producer a separate range of event IDs.
void producer(std::shared_ptr<EventBuffer> theBuffer, int loops, int producerId) {
    for (int i = 0; i < loops; ++i) {
        auto e = std::make_shared<Event>(producerId * loops + i);
        theBuffer->put(e);
    }
}

// Change 7: Consume exactly the requested number of events and record progress.
void consumer(std::shared_ptr<EventBuffer> theBuffer, int loops,
              std::atomic<int>& consumed) {
    for (int i = 0; i < loops; ++i) {
        auto e = theBuffer->get();
        e->consume();
        ++consumed;
    }
}

int main() {
    auto aBuffer = std::make_shared<EventBuffer>(size);
    std::atomic<int> consumed(0);
    std::vector<std::thread> vt;
    vt.reserve(num_threads);

    // Change 8: Replace the undefined barrier tasks with 50 producers and
    // 50 consumers. Balanced workloads allow every thread to finish.
    for (int i = 0; i < num_threads / 2; ++i) {
        vt.emplace_back(producer, aBuffer, numLoops, i);
        vt.emplace_back(consumer, aBuffer, numLoops, std::ref(consumed));
    }

    // Change 9: Join all threads and report the verified consumption count.
    for (auto& t : vt) t.join();
    const int expected = (num_threads / 2) * numLoops;
    std::cout << "Total consumed: " << consumed.load() << " / " << expected << '\n';
    return consumed.load() == expected ? 0 : 1;
}
