# Lab Five - Dining Philosophers
Github link: https://github.com/Guanshuo6/ConcurrentDevelopment/tree/main/Lab05/Lab05
Student name : Feng Guanshuo
Student number: C00278723
## Project description

This Go program demonstrates the Dining Philosophers problem using five goroutines and five buffered channels as binary semaphores. Each philosopher thinks, acquires two forks, eats, and releases both forks. Resource ordering prevents the deadlock in the original template.

## Licence

GNU General Public License, version 3 or later (GPL-3.0-or-later). The Go template states that it uses the GPL without specifying a version; this project follows the GPL version notice in the supplied C++ example. The full GPL v3 text is provided in `LICENSE`.

## Authors

- Original template: Joseph Kehoe (21 October 2024).
- This lab version adapts the original Go template with a deadlock prevention solution, comments and tests.

## Installation and requirements

- Go 1.22 or later (required for `math/rand/v2`).
- Windows, macOS or Linux with a supported Go installation.
- No external libraries are required; all imports are from the Go standard library.

Extract the project or clone its repository, then open a terminal in the project directory. Verify the Go installation with `go version`.

## Running the program

```bash
go run .
```

Five philosophers each eat three meals. The order of the output varies because the goroutines run concurrently. The final message is `All philosophers have finished eating.`

## Deadlock prevention

In the original program, each philosopher acquires its own fork before trying to acquire the next fork. If all five obtain their first fork, each may wait indefinitely for the next one.

The modified program assigns each fork a number and always acquires the smaller number first. For example, philosopher 4 acquires fork 0 before fork 4. A circular wait is impossible because each philosopher holding one fork can only wait for a higher-numbered fork. The capacity-one channels still ensure that each fork has at most one owner. Forks are released after eating.

The program uses a finite meal count and `defer wg.Done()` so that `main` can wait for completion. Short random delays keep the demonstration practical.

## Testing

```bash
go test ./...
go test -race -count=10 ./...
go vet ./...
```

The tests check the fork acquisition order, exclusive ownership, repeated concurrent acquisition, release of all forks and termination of the workers. The stress test performs 1,000 meals per philosopher without simulated thinking or eating delays. The race detector requires a supported platform and C toolchain with CGO enabled.

## Files

| File | Description |
| --- | --- |
| `dinPhil.go` | Modified Go implementation with English comments explaining each major change. |
| `dinPhil_test.go` | Automated tests for fork ordering, concurrent ownership and completion. |
| `go.mod` | Go module configuration. |
| `README.md` | Project documentation. |
| `LICENSE` | Full GPL version 3 licence text. |

## TODO and limitations

- Consider making the number of philosophers and meals configurable from the command line.
- Investigate a fair scheduling strategy if starvation prevention is required. Resource ordering prevents circular-wait deadlocks, but does not guarantee fairness or bounded waiting.
- The current implementation assumes at least two philosophers and an immutable map of consecutively numbered forks.

The original C++ example is a reference and is not included in this Go module.
