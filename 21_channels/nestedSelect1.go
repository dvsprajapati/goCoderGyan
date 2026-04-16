// Example 1: Worker with Graceful Shutdown & Job Timeout

func workerWithNestedSelect(ctx context.Context, jobs <-chan int, results chan<- int) {
    for {
        select {
        case <-ctx.Done():  // Outer: Check for shutdown
            fmt.Println("Worker shutting down")
            return
            
        case job, ok := <-jobs:  // Outer: Get job
            if !ok {
                return
            }
            
            // Inner select: Process job with timeout
            select {
            case <-time.After(3 * time.Second):  // Job timeout
                fmt.Printf("Job %d timed out\n", job)
                
            case <-ctx.Done():  // Check cancellation during job
                fmt.Printf("Cancelled while processing job %d\n", job)
                return
                
            default:  // Actually process the job
                result := processJob(job)
                
                // Try to send result
                select {
                case results <- result:
                    fmt.Printf("Sent result for job %d\n", job)
                case <-ctx.Done():
                    fmt.Printf("Cancelled while sending result for job %d\n", job)
                }
            }
        }
    }
}

func processJob(job int) int {
    time.Sleep(time.Duration(job%3) * time.Second)
    return job * 2
}
