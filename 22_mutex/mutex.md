What is Race Condition?
A race condition happens when multiple goroutines access and modify shared data at the same time, and the final result becomes unpredictable.
“If two goroutines write/read the same variable without control, the result depends on timing → that’s a race condition.”

What are Mutexes?
Mutexes (mutual exclusion locks) are used to protect shared resources from concurrent access, preventing race conditions.

sync.Mutex synchronize shared resource between multiple go routine.(When writes are frequent or critical sections are very short)
sync.RWMutex -- Multiple Readers at the same time,only one writer and no readers during writer (When reads are much more frequent than writes (90%+ reads))


When to Use Mutexes:
1. Protecting shared mutable state accessed by multiple goroutines
2. Critical sections where only one goroutine should execute at a time
3. Read-heavy workloads (use RWMutex)
4. Complex data structures that need atomic updates

Mutex Types:
1. sync.Mutex: Basic mutual exclusion lock
2. sync.RWMutex: Read-write lock (multiple readers, single writer)
3. sync.Once: One-time initialization

Best Practices:
1. Always use defer mu.Unlock() (except in specific performance cases)
2. Keep critical sections small - do expensive work outside locks
3. Document thread safety of your types and methods
4. Use RWMutex for read-heavy, write-rarely scenarios
5. Never copy mutexes - use pointers or embed in structs
6. Establish lock ordering to prevent deadlocks

Common Patterns:
1. Embed mutex in struct for protected fields
2. Use Once.Do for safe one-time initialization
3. Shard mutexes (multiple mutexes) for high contention
4. Combine with channels for complex synchronization

Performance Considerations:
1. Mutex operations have overhead (acquire/release)
2. Contention reduces performance significantly
3. Consider lock-free algorithms or atomic operations when possible
4. Profile to identify contention hotspots

Testing:
1. Always run with -race flag to detect data races
2. Test under concurrent load
3. Consider using deadlock detection tools

Alternatives to Consider:
1. Channels for communication-based synchronization
2. Atomic operations (sync/atomic) for simple counters
3. WaitGroups for coordinating goroutine completion
4. Contexts for cancellation and deadlines

Mutexes are fundamental for safe concurrent programming in Go. When used correctly, they enable you to build efficient, thread-safe data structures and systems. However, they should be used judiciously - often, channel-based communication or higher-level abstractions can lead to cleaner, more maintainable concurrent code.


Best Practices Summary
Do's:
1. Always use defer mu.Unlock() immediately after Lock()
2. Keep critical sections short - release locks quickly
3. Use RWMutex for read-heavy workloads
4. Lock in consistent order to prevent deadlocks
5. Document locking requirements in complex systems

Don'ts:
1. Never copy a mutex - use pointers instead
2. Don't hold locks during I/O operations
3. Avoid nested locks when possible
4. Don't expose mutexes in public APIs
5. Never unlock an unlocked mutex (panic)

Advanced Patterns:
1. TryLock() for non-blocking attempts
2. Lock hierarchies for complex systems
3. Lock-free algorithms for extreme performance
4. Channel-based synchronization as alternative

