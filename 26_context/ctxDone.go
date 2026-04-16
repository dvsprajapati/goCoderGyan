// ctx.Done() work only when we cancel context?
// Yes, ctx.Done() returns a channel that only signals when the context is cancelled or times out.

// How ctx.Done() Works:
// 1. Basic Behavior:
ctx, cancel := context.WithCancel(context.Background())

// ctx.Done() returns a channel
doneChan := ctx.Done()

// Initially, this channel is NOT ready
select {
case <-doneChan:
    fmt.Println("Cancelled")  // Won't print yet
default:
    fmt.Println("Not cancelled")  // Prints this
}

// When you call cancel()...
cancel()

// Now ctx.Done() channel is closed
select {
case <-doneChan:
    fmt.Println("Cancelled")  // Now prints this
}


// 2. Different Context Types:
// 1. Cancel Context - Done() signals when cancel() is called
ctx1, cancel1 := context.WithCancel(context.Background())
// ctx1.Done() ← Channel closes when cancel1() is called

// 2. Timeout Context - Done() signals when timeout occurs
ctx2, cancel2 := context.WithTimeout(context.Background(), 5*time.Second)
// ctx2.Done() ← Channel closes after 5 seconds automatically

// 3. Deadline Context - Done() signals when deadline passes
ctx3, cancel3 := context.WithDeadline(context.Background(), deadlineTime)
// ctx3.Done() ← Channel closes at deadlineTime

// 🧪 DEMO: See When Done() Signals

package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	fmt.Println("=== Testing ctx.Done() ===")

	// Test 1: WithCancel
	fmt.Println("\n1. WithCancel Context:")
	ctx1, cancel1 := context.WithCancel(context.Background())
	
	go func() {
		<-ctx1.Done()  // Blocks until cancelled
		fmt.Println("  Context 1 cancelled!")
	}()
	
	time.Sleep(100 * time.Millisecond)
	fmt.Println("  Calling cancel()...")
	cancel1()  // This triggers ctx1.Done()
	time.Sleep(100 * time.Millisecond)

	// Test 2: WithTimeout
	fmt.Println("\n2. WithTimeout Context:")
	ctx2, cancel2 := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel2()
	
	select {
	case <-time.After(2 * time.Second):
		fmt.Println("  Time.After fired")
	case <-ctx2.Done():
		fmt.Println("  ctx2.Done() fired (timeout)")
	}

	// Test 3: Multiple goroutines
	fmt.Println("\n3. Multiple goroutines:")
	ctx3, cancel3 := context.WithCancel(context.Background())
	
	for i := 1; i <= 3; i++ {
		go func(id int) {
			<-ctx3.Done()
			fmt.Printf("  Goroutine %d: Got cancellation\n", id)
		}(i)
	}
	
	time.Sleep(500 * time.Millisecond)
	fmt.Println("  Cancelling context...")
	cancel3()  // All 3 goroutines receive signal
	time.Sleep(500 * time.Millisecond)
}

// 🔍 Key Insights About ctx.Done():
// 1. It's a Channel That CLOSES

ctx, cancel := context.WithCancel(context.Background())
doneChan := ctx.Done()

// Before cancel: channel is open
fmt.Println(<-doneChan)  // Blocks forever

cancel()
// After cancel: channel is CLOSED
val, ok := <-doneChan
fmt.Println(val)  // zero value (struct{}{})
fmt.Println(ok)   // false - channel closed!

// 2. It Doesn't Send Values

ctx, cancel := context.WithCancel(context.Background())

go func() {
    // This receives zero value when channel closes
    <-ctx.Done()  
    // Returns struct{}{}, but you usually don't use the value
    fmt.Println("Received cancellation")
}()

cancel()

// 3. You Can Check Without Blocking
ctx, cancel := context.WithCancel(context.Background())

// Method 1: Check ctx.Err()
if ctx.Err() != nil {
    // Already cancelled
}

// Method 2: Non-blocking select
select {
case <-ctx.Done():
    // Cancelled
default:
    // Not cancelled, continue
}

🎯 Practical Example in Your Worker:

func worker(ctx context.Context, id int, jobsChan <-chan int, resultChan chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done()
	
	for {
		select {
		case <-ctx.Done():  // ⭐ LISTENING FOR CANCELLATION
			fmt.Printf("Worker %d: Context cancelled, shutting down\n", id)
			return  // Exit goroutine
			
		case job, ok := <-jobsChan:
			if !ok {
				// Jobs channel closed normally
				return
			}
			
			// Process job...
		}
	}
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	
	// Start worker with context
	go worker(ctx, 1, jobsChan, resultChan, &wg)
	
	// After 3 seconds, ctx.Done() will signal
	// Worker will see <-ctx.Done() and exit
}

🔄 How It Works Internally:

// Simplified view of what happens:
type cancelCtx struct {
    done chan struct{}  // The actual channel
}

func (c *cancelCtx) Done() <-chan struct{} {
    return c.done  // Returns the channel
}

// When cancel() is called:
func (c *cancelCtx) cancel() {
    close(c.done)  // ⭐ CLOSES the channel!
    // All goroutines waiting on <-ctx.Done() will unblock
}


🚨 Important: Common Misunderstandings
Myth 1: "Done() sends a value"

// ❌ WRONG thinking:
val := <-ctx.Done()  // "I'm getting a cancellation value"

// ✅ REALITY: Channel closes, you get zero value
<-ctx.Done()  // Blocks until channel closes, returns struct{}{}


Myth 2: "I need to call Done() repeatedly"
// ❌ WRONG:
for {
    <-ctx.Done()  // Only works once!
    // After first time, channel is closed
    // Subsequent reads return immediately
}

// ✅ CORRECT: Use select pattern
for {
    select {
    case <-ctx.Done():
        return  // Exit when cancelled
    case job := <-jobs:
        process(job)
    }
}

Myth 3: "Done() works without cancel/timeout"

// ❌ WRONG: Plain context never cancels
ctx := context.Background()
<-ctx.Done()  // Blocks FOREVER! Never signals

// ✅ Use WithCancel, WithTimeout, or WithDeadline


📊 When ctx.Done() Signals:
Context Type		ctx.Done() signals when...
WithCancel			cancel() function is called
WithTimeout			Specified duration elapses
WithDeadline		Specified time passes
Background/TODO		NEVER (blocks forever)
Child context		Parent OR child cancels

💡 Simple Test to Understand:

func testDone() {
    fmt.Println("Starting test...")
    
    ctx, cancel := context.WithCancel(context.Background())
    
    // Start listening for Done()
    go func() {
        fmt.Println("Waiting for ctx.Done()...")
        <-ctx.Done()
        fmt.Println("Got ctx.Done() signal!")
    }()
    
    // Wait a bit
    time.Sleep(1 * time.Second)
    
    // Now cancel
    fmt.Println("Calling cancel()...")
    cancel()
    
    // Wait to see output
    time.Sleep(500 * time.Millisecond)
}

Output:

Starting test...
Waiting for ctx.Done()...
Calling cancel()...
Got ctx.Done() signal!   ← AFTER cancel() is called

✅ Final answer (short)
✅ No, ctx.Done() is not only for manual cancel
It also fires on timeout, deadline, or parent cancellation.