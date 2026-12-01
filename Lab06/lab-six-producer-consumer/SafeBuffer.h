/* SafeBuffer.h --- 
 * 
 * Filename: SafeBuffer.h
 * Description: 
 * Author: Joseph
 * Maintainer: 
 * Created: Tue Jan  8 12:30:23 2019 (+0000)
 * Version: 
 * Package-Requires: ()
 * Last-Updated: Tue Jan  8 12:30:25 2019 (+0000)
 *           By: Joseph
 *     Update #: 1
 * URL: 
 * Doc URL: 
 * Keywords: 
 * Compatibility: 
 * 
 */

/* Commentary: 
 * 
 * 
 * 
 */

/* Change Log:
 * 
 * 
 */

/* This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU General Public License as published by
 * the Free Software Foundation, either version 3 of the License, or (at
 * your option) any later version.
 * 
 * This program is distributed in the hope that it will be useful, but
 * WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the GNU
 * General Public License for more details.
 * 
 * You should have received a copy of the GNU General Public License
 * along with this program.  If not, see <http://www.gnu.org/licenses/>.
 */

/* Code: */

#ifndef SAFE_BUFFER_H
#define SAFE_BUFFER_H
#include "Semaphore.h"
#include <mutex>
#include <queue>
#include <stdexcept>
#include <type_traits>
#include <utility>

// Change 2: Implement a bounded FIFO buffer using two counting semaphores
// and a mutex. The semaphores track free slots and available items.
template <typename T>
class SafeBuffer {
    std::queue<T> buffer_;
    std::mutex mutex_;
    Semaphore freeSlots_;
    Semaphore availableItems_;

public:
    explicit SafeBuffer(unsigned int capacity)
        : freeSlots_(capacity), availableItems_(0) {
        if (capacity == 0) throw std::invalid_argument("Capacity must be positive");
    }

    // Change 3: Wait for space before locking the queue; never wait
    // on a semaphore while holding the queue mutex.
    void put(const T& item) {
        freeSlots_.Wait();
        try {
            std::lock_guard<std::mutex> lock(mutex_);
            buffer_.push(item);
        } catch (...) {
            freeSlots_.Signal();
            throw;
        }
        availableItems_.Signal();
    }

    // Change 4: Wait for an item, remove it in FIFO order, then free a slot.
    // T must have a non-throwing move constructor (e.g. shared_ptr or int).
    T get() {
        static_assert(std::is_nothrow_move_constructible<T>::value,
                      "SafeBuffer requires a non-throwing move constructor");
        availableItems_.Wait();
        T item = [this]() {
            std::lock_guard<std::mutex> lock(mutex_);
            T value = std::move(buffer_.front());
            buffer_.pop();
            return value;
        }();
        freeSlots_.Signal();
        return item;
    }
};
#endif

/* SafeBuffer.h ends here */
