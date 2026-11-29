## 1. Overlapping resource cases

- [x] 1.1 Run each client's resource cases in a child of the test program, started at the same time, with the built
      candidate; the parent fails with a failing child's output. Done when the test passes under the race detector with
      `native_resource_acceptance`, takes about one deadline instead of two, and fails when a child's case fails.
