🎯 What is select?
select is Go's control structure for multiplexing multiple channel operations. It allows a goroutine to wait on multiple channels simultaneously.

what is select statment in go lang?
The `select` statment in go allows you to handle multiple channel operations simutanously, proceeding when one is ready

why is it useful?
It helps manage concurrency, prevents freezing when no channels are ready and handles timeouts to avoid indefinite waits.

How do Timeouts work in `select`?
Timeout prevents indefinite waits;use time.After(d) to return a channel thats sends the current time after duration `d`

what is Default case in `select`?
The `Default` case prevents blocking when no channels are ready, enabling non-blocking patterns.


📊 Basic Syntax:
select {
case msg1 := <-ch1:
    // Handle message from ch1
case msg2 := <-ch2:
    // Handle message from ch2
case ch3 <- data:
    // Successfully sent data to ch3
default:
    // No channel ready means non-blocking, execute default
}

1️⃣ Basic Channel Operations
Waiting on Multiple Channels:
func basicSelect() {
    ch1 := make(chan string)
    ch2 := make(chan string)
    
    go func() {
        time.Sleep(1 * time.Second)
        ch1 <- "from ch1"
    }()
    
    go func() {
        time.Sleep(2 * time.Second)
        ch2 <- "from ch2"
    }()
    
    for i := 0; i < 2; i++ {
        select {
        case msg1 := <-ch1:
            fmt.Println("Received:", msg1)  // This fires first
        case msg2 := <-ch2:
            fmt.Println("Received:", msg2)  // This fires second
        }
    }
}

Sending or Receiving:
func sendReceiveSelect() {
    requests := make(chan int, 5)
    results := make(chan int, 5)
    
    // Worker
    go func() {
        for req := range requests {
            time.Sleep(time.Second)
            results <- req * 2
        }
    }()
    
    // Client using select
    go func() {
        for i := 1; i <= 5; i++ {
            select {
            case requests <- i:  // Try to send request
                fmt.Printf("Sent request %d\n", i)
            case result := <-results:  // Try to receive result
                fmt.Printf("Got result: %d\n", result)
            }
        }
    }()
}

2️⃣ Common select Patterns
Pattern 1: Timeout Pattern
func timeoutPattern() {
    ch := make(chan string)
    
    go func() {
        time.Sleep(3 * time.Second)
        ch <- "result"
    }()
    
    select {
    case res := <-ch:
        fmt.Println("Success:", res)
    case <-time.After(2 * time.Second):  // ⭐ Most important use!
        fmt.Println("Timeout! Took too long")
    }
}

Pattern 2: Non-blocking Operations
func nonBlockingPattern() {
    ch := make(chan int)
    
    select {
    case val := <-ch:
        fmt.Println("Got:", val)
    default:  // ⭐ Execute if no channel is ready
        fmt.Println("Channel not ready, doing other work")
    }
    
    // Non-blocking send
    select {
    case ch <- 42:
        fmt.Println("Sent successfully")
    default:
        fmt.Println("Couldn't send (channel full/blocked)")
    }
}