1. What are Goroutines?
A goroutine is a lightweight concurrent function execution managed by the Go runtime.
A goroutine lets you run a function asynchronously without blocking the main execution.
go keyword → runs function asynchronously

2. Introducing WaitGroups
WaitGroups are used to wait for a collection of goroutines to finish executing.

Key Concepts
    Lightweight : Starts with ~2KB stack (very cheap vs OS threads)
    Managed by Go runtime : Uses scheduler (G-M-P model)
    Concurrency primitive : Enables handling multiple tasks
    Non-blocking execution: Runs independently

Goroutines:
1. Lightweight (2KB stack, grows as needed)
2. Managed by Go runtime (not OS threads)
3. Multiplexed onto OS threads (M:N scheduling)
4. go keyword starts a goroutine
5. Main goroutine exits → all goroutines terminate

WaitGroups:
1. Add(n): Increment counter by n
2. Done(): Decrement counter by 1 (use defer wg.Done())
3. Wait(): Block until counter is 0
4. Always pass by reference (*sync.WaitGroup)
5. Counter cannot go negative (panic)

Best Practices:
1. Always use defer wg.Done() to ensure it's called
2. Call Add() before starting goroutine, not inside it
3. Pass WaitGroup by pointer to avoid copying
4. Consider rate limiting for large numbers of goroutines
5. Use context for cancellation when needed
6. Monitor goroutine leaks (goroutines that never exit)

When to Use WaitGroups:
1. Waiting for a fixed number of goroutines to complete
2. Batch processing tasks
3. Parallel computation
4. Worker pools
5. Any scenario where you need to wait for concurrent operations

Alternatives to WaitGroups:
1. Channels: For communication and simple synchronization
2. errgroup: When you need error propagation
3. sync.Once: For one-time initialization
4. Context: For cancellation and deadlines

WaitGroups are the go-to solution for waiting on multiple goroutines to complete. They're simple, efficient, and when used correctly, make concurrent programming in Go clean and predictable.


What is go routine leak and how we can prevent it?

A goroutine leak happens when a goroutine remains blocked or running indefinitely even though the application no longer needs it. This usually occurs due to blocked channel operations, infinite loops without cancellation, or improper channel handling. Over time, leaked goroutines consume memory and CPU resources and can degrade system performance. 

We can prevent goroutine leaks by using context cancellation, proper channel closing, timeouts with select, and controlled goroutine creation such as worker pools.


Goroutine Leak (Interview Definition)

A goroutine leak occurs when a goroutine is created but never terminates and remains blocked or running indefinitely, even though the program no longer needs it.
These leaked goroutines continue consuming memory, CPU, and scheduler resources, which can degrade application performance over time.

Common Causes of Goroutine Leaks
    1. Waiting on a channel forever
    2. Sending to a channel with no receiver
    3. Infinite loops without exit condition
    4. Not closing channels


Why Goroutine Leaks Are Dangerous

Although goroutines are lightweight, if many of them remain stuck:
    => Memory usage increases
    => CPU scheduling overhead increases
    => Application performance degrades
    => In long-running systems (APIs, microservices), it can lead to system crashes

Short Interview Answer:
    A goroutine leak happens when a goroutine remains blocked or running indefinitely even though the application no longer needs it. This usually occurs due to blocked channel operations, infinite loops without cancellation, or improper channel handling. Over time, leaked goroutines consume memory and CPU resources and can degrade system performance. We can prevent goroutine leaks by using context cancellation, proper channel closing, timeouts with select, and controlled goroutine creation such as worker pools.


Memory Leak (Definition)

A memory leak occurs when a program allocates memory but does not release it even when it is no longer needed. As a result, memory usage keeps increasing over time, which can degrade performance and eventually crash the application.

In Go, although there is a Garbage Collector (GC) that automatically frees unused memory, memory leaks can still occur if objects remain referenced and therefore cannot be garbage collected.


Why Memory Leaks Are Dangerous

If memory leaks occur in long-running systems like APIs or microservices:
    => Memory usage continuously increases
    => Garbage collection overhead increases
    => Application performance degrades
    => System may eventually crash due to Out Of Memory (OOM)

Common Causes of Memory Leaks in Go

1. Holding References to Unused Objects 
    If objects remain referenced, GC cannot free them.
    example : 
        var cache []*User
        func addUser(u *User) {
            cache = append(cache, u)
        }
    If the cache keeps growing and old objects are never removed, memory keeps increasing.

2. Goroutine Leaks Holding Memory
    Leaked goroutines may hold references to memory.
    example: 
        go func() {
            for {
                data := make([]byte, 1024)
                process(data)
            }
        }()
        If this goroutine never exits, memory keeps accumulating.

3. Large Slices Referencing Small Data
    example:
       data := make([]byte, 1<<20) // 1MB
       small := data[:10]
    Even though small contains only 10 bytes, it still references the entire 1MB array, preventing GC from freeing it.

4. Not Closing Resources
    example: file, _ := os.Open("data.txt")
    If files, database connections, or network resources are not closed, memory and system resources may leak.

How to Fix or Prevent Memory Leaks

1. Remove Unnecessary References
    Ensure unused objects are removed from structures like maps or slices.
    example: delete(cache, key)

2. Properly Close Resources
    Always close files, database connections, and network connections.
    example: 
        file, err := os.Open("data.txt")
        if err != nil {
            return err
        }
        defer file.Close()

3. Avoid Slice Reference Leaks
    Instead of slicing a large array:
    small := data[:10]

    Create a new slice:   
    small := make([]byte, 10)
    copy(small, data[:10])     

4. Stop Goroutines Properly
    Use context cancellation.
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()
    This ensures goroutines exit when no longer needed.

5. Use Memory Profiling Tools
    Go provides built-in tools to detect leaks.

    Example using pprof: import _ "net/http/pprof"
Then analyze memory usage:
    go tool pprof http://localhost:6060/debug/pprof/heap    


Short Interview Answer: 
    A memory leak occurs when memory is allocated but not released even though the program no longer needs it. In Go, memory leaks usually happen when objects remain referenced, preventing the garbage collector from freeing them. Common causes include growing caches, goroutine leaks, large slice references, and not closing resources. We can prevent memory leaks by removing unnecessary references, closing resources properly, managing goroutines with context cancellation, and monitoring memory usage using profiling tools like pprof.    
