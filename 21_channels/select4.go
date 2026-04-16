import (
	"fmt"
	"time"
)

// 4️⃣ Advanced Select Patterns
// Pattern 4: Priority Channel Selection

func prioritySelect() {
	highPriority := make(chan string, 10)
	lowPriority := make(chan string, 10)

	// Always check high priority first
	for {
		select {
		case job := <-highPriority:
			fmt.Println("High priority:", job)
			continue // Go back to check high priority again
		default:
			// No high priority jobs, check low priority
			select {
			case job := <-highPriority: // Check again (race condition)
				fmt.Println("High priority:", job)
			case job := <-lowPriority:
				fmt.Println("Low priority:", job)
			case <-time.After(5 * time.Second):
				fmt.Println("No jobs for 5 seconds, exiting")
				return
			}
		}
	}
}

// 5️⃣ Common Pitfalls & Solutions
// Pitfall 1: Infinite Blocking
// ❌ BAD: May block forever
func badSelect() {
	ch := make(chan int)

	select {
	case <-ch: // No sender, blocks forever!
		fmt.Println("Received")
	}
}

// ✅ GOOD: Add timeout or default
func goodSelect() {
	ch := make(chan int)

	select {
	case <-ch:
		fmt.Println("Received")
	case <-time.After(1 * time.Second):
		fmt.Println("Timeout")
	}
}

// Pitfall 2: Random Selection Unfairness
// ⚠️ WARNING: select chooses RANDOMLY if multiple ready
func randomSelect() {
	ch1 := make(chan string, 100)
	ch2 := make(chan string, 100)

	// Fill both channels
	for i := 0; i < 100; i++ {
		ch1 <- fmt.Sprintf("ch1-%d", i)
		ch2 <- fmt.Sprintf("ch2-%d", i)
	}

	// This may not be 50/50!
	ch1Count, ch2Count := 0, 0
	for i := 0; i < 100; i++ {
		select {
		case <-ch1:
			ch1Count++
		case <-ch2:
			ch2Count++
		}
	}

	fmt.Printf("ch1: %d, ch2: %d\n", ch1Count, ch2Count)
}

// Pitfall 3: Nil Channels
func nilChannelSelect() {
	var ch chan int // nil channel

	select {
	case <-ch: // ❌ Blocks forever on nil channel
		fmt.Println("Received")
	default:
		fmt.Println("Default") // ✅ Safe
	}

	// Nil channels in select:
	// - Receive from nil: blocks forever
	// - Send to nil: blocks forever
	// - Useful for disabling cases
}

