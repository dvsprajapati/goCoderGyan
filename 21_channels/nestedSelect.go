// Case 1: Priority Handling

func prioritySelect() {
    highPriority := make(chan string, 5)
    lowPriority := make(chan string, 5)
    
    for {
        // Outer select: Always check high priority first
        select {
        case job := <-highPriority:
            fmt.Println("Processing HIGH priority:", job)
            // Process immediately
            
        default:
            // No high priority jobs, check low priority
            select {
            case job := <-highPriority: // Check again (race condition)
                fmt.Println("Processing HIGH priority (delayed):", job)
            case job := <-lowPriority:
                fmt.Println("Processing LOW priority:", job)
            case <-time.After(2 * time.Second):
                fmt.Println("No jobs, waiting...")
            }
        }
    }
}

func main() {
    go prioritySelect()
    
    // Simulate jobs
    go func() {
        lowPriority <- "low job 1"
        highPriority <- "URGENT job"
        lowPriority <- "low job 2"
    }()
    
    time.Sleep(3 * time.Second)
}