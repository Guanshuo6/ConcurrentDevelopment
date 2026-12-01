CXX ?= g++
CXXFLAGS ?= -std=c++11 -Wall -Wextra -Wpedantic -O2 -pthread
.PHONY: all test clean
all: producer_consumer
producer_consumer: main.cpp Event.h SafeBuffer.h Semaphore.h Semaphore.cpp
	$(CXX) $(CXXFLAGS) main.cpp Semaphore.cpp -o $@
buffer_test: test_buffer.cpp SafeBuffer.h Semaphore.h Semaphore.cpp
	$(CXX) $(CXXFLAGS) test_buffer.cpp Semaphore.cpp -o $@
test: buffer_test
	./buffer_test
clean:
	rm -f producer_consumer buffer_test
