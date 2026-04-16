In Go, select is like a switch for channels ✅
It lets a goroutine wait on multiple channel operations at the same time.

✅ Why select is used?

You use select when you want to handle:
    => receiving from multiple channels
    => sending to multiple channels
    => timeouts
    => cancellation using context.Done() (When a context gets cancelled (manually or because of timeout/deadline), Go closes the channel ctx.Done())


✅ Basic example (receive from 2 channels)
select {
case msg1 := <-ch1:
    fmt.Println("from ch1:", msg1)
case msg2 := <-ch2:
    fmt.Println("from ch2:", msg2)
}
👉 Whichever channel is ready first, that case runs.

✅ default case (non-blocking select)
select {
case msg := <-ch:
    fmt.Println(msg)
default:
    fmt.Println("no data available")
}
👉 If no channel is ready, it immediately runs default.


✅ Timeout using time.After
select {
case msg := <-ch:
    fmt.Println("got:", msg)
case <-time.After(2 * time.Second):
    fmt.Println("timeout!")
}

✅ Select with context cancel
select {
case <-ctx.Done():
    fmt.Println("cancelled:", ctx.Err())
case msg := <-ch:
    fmt.Println("received:", msg)
}

🔥 Key Points

✅ select blocks until one channel is ready
✅ If multiple cases are ready → Go picks one randomly
✅ default makes it non-blocking

// Key Takeaways:
1. select waits on multiple channel operations
2. It picks a random ready case (if multiple are ready)
3. Always include timeout for production code
4. Use with contexts for graceful shutdown
5. default case makes operations non-blocking
6. Nil channels block forever in select
7. select is essential for writing robust concurrent Go programs!

Nested Select 
Yes, absolutely! You can write nested select statements in Go. This is a powerful pattern for handling complex concurrent scenarios.

select {
case <-ch1:
    select {
    case <-ch2:
        // Both ch1 and ch2 received
    default:
        // Only ch1 received
    }
case <-ch3:
    // ch3 received
}


