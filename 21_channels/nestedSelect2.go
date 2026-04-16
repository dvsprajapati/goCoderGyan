package main

import (
	"fmt"
	"time"
)

//Example 2: Rate Limiter with Priority

func rateLimiterWithPriority() {
	regularJobs := make(chan string, 10)
	urgentJobs := make(chan string, 10)
	limiter := time.Tick(100 * time.Millisecond) // 10 jobs/sec

	for {
		select {
		case <-limiter: // Rate limit tick
			// Inner select: Priority handling
			select {
			case urgentJob := <-urgentJobs:
				fmt.Println("[URGENT]", urgentJob)
			case regularJob := <-regularJobs:
				fmt.Println("[REGULAR]", regularJob)
			default:
				// No jobs, skip this tick
			}

		case urgentJob := <-urgentJobs: // Urgent bypasses rate limit
			fmt.Println("[URGENT-BYPASS]", urgentJob)
		}
	}
}

func main() {

	rateLimiterWithPriority()
}
