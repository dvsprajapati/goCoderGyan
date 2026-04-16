What are Channels?
Channels are a typed conduit through which you can send and receive values with the channel operator <-. They are the primary way Goroutines communicate and synchronize execution.

https://www.youtube.com/watch?v=NMNfVsWGAps&list=PLxBfKGlYrg-EeaUvv1QYxARbVT_50ihMz&index=3

Channel Types
   1. Unbuffered Channels (Synchronous)
   2. Buffered Channels (Asynchronous)

Unbuffered Channels Characteristics:
    1. Zero capacity
    2. Synchronous communication
    3. Sender blocks until receiver is ready
    4. Receiver blocks until sender is ready   

Buffered Channels Characteristics:
    1. Has capacity > 0
    2. Asynchronous up to buffer capacity
    3. Sender blocks only when buffer is full
    4. Receiver blocks only when buffer is empty

1. Send Operation
ch <- value // Send 'value' to channel 'ch'


2. Receive Operation
value := <-ch  // Receive from 'ch', assign to 'value'
<-ch           // Receive and discard value
value, ok := <-ch // Check if channel is closed

3. Close Operation
close(ch) // Close the channel

Rules for Closing:
    1. Only the sender should close channels
    2. Closing a closed channel causes panic
    3. Receiving from closed channel returns zero value immediately

Performance Tips
    1. Use buffered channels when sender and receiver operate at different speeds
    2. Prefer smaller buffers (1-10) unless you have specific needs
    3. Avoid frequent allocations by reusing channels
    4. Close channels to signal completion and prevent goroutine leaks
    5. Use struct{} for signals (zero memory allocation):

Essential Operations:
    1. Create: make(chan T) or make(chan T, capacity)
    2. Send: ch <- value
    3. Receive: value := <-ch or value, ok := <-ch
    4. Close: close(ch)
    5. Range: for value := range ch


Common Patterns:
    1. Worker Pool: Fixed number of goroutines processing jobs
    2. Pipeline: Series of processing stages
    3. Fan-Out/Fan-In: Distribute work, collect results
    4. Pub/Sub: Broadcast messages to multiple subscribers
    5. Heartbeat: Monitor goroutine health

When to Use Channels:
1. Communication between goroutines
2. Synchronization without locks
3. Pipeline processing
4. Event broadcasting
5. Rate limiting

When Not to Use Channels:
1. Simple data sharing (consider mutex)
2. Performance-critical sections (channels have overhead)
3. When a simpler solution exists