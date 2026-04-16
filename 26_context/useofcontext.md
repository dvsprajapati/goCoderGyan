📊 Step-by-Step Identification Process

Step 1: Map Your Goroutine Flow
// Visualize your program flow
func main() {
    // Main routine
    go worker1()          // ← Spawns goroutine #1
    go worker2()          // ← Spawns goroutine #2
    processMain()         // ← Main routine work
}

Step 2: Identify Critical Paths
Look for these execution chains:

// ❌ Problem: No context in chain
func handleRequest() {
    go func() {           // G1
        data := fetch()   // G2 (nested goroutine)
        go process(data)  // G3 (another nested)
    }()
}

// ✅ Solution: Pass context through chain
func handleRequest(ctx context.Context) {
    go func(ctx context.Context) {           // G1
        data := fetch(ctx)                    // G2 - context passed
        go process(ctx, data)                 // G3 - context passed
    }(ctx)
}

🔍 SPOT THE HOTSPOTS - Where Context is Critical
1. Entry Points (Always Start Here)

// HTTP Server
func handler(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()  // ⭐ ALREADY HAS CONTEXT
    // Pass this ctx to ALL goroutines started here
    go processUserRequest(ctx, userID)
    go sendNotification(ctx, userID)
}

// CLI Tool with Timeout
func main() {// HTTP Server
func handler(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()  // ⭐ ALREADY HAS CONTEXT
    // Pass this ctx to ALL goroutines started here
    go processUserRequest(ctx, userID)
    go sendNotification(ctx, userID)
}

// CLI Tool with Timeout
func main() {
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    // Pass ctx to ALL workers
    runBatchJob(ctx)
}

// Cron Job
func scheduledTask() {
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
    defer cancel()
    // Pass ctx to processing functions
    processData(ctx)
}
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    // Pass ctx to ALL workers
    runBatchJob(ctx)
}

// Cron Job
func scheduledTask() {
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
    defer cancel()
    // Pass ctx to processing functions
    processData(ctx)
}

2. Blocking Operations (Immediate Red Flag)

func worker() {
    // These operations BLOCK - need context:
    
    // 1. Network calls
    resp, err := http.Get(url)                    // ⭐ NEEDS CONTEXT
    
    // 2. Channel operations
    data := <-inputChan                          // ⭐ NEEDS CONTEXT
    
    // 3. File I/O on large files
    content, _ := ioutil.ReadFile("huge.log")    // ⭐ NEEDS CONTEXT
    
    // 4. Database queries
    db.Query("SELECT * FROM big_table")          // ⭐ NEEDS CONTEXT
    
    // 5. Sleeps/Delays
    time.Sleep(10 * time.Second)                 // ⭐ NEEDS CONTEXT
}

3. Resource Acquisition Points

func process() {
    // Acquiring resources that need cleanup:
    conn := pool.Get()          // ⭐ Database connection
    lock.Lock()                 // ⭐ Mutex lock
    file, _ := os.Open(path)   // ⭐ File handle
    mem := make([]byte, 1GB)   // ⭐ Large memory
    
    // If ANY of above exist, you need context
    // to ensure proper cleanup on cancellation
}

4. Loops (Check Exit Conditions)
func consumer() {
    // Loop types that need context:
    
    // ❌ Infinite loop - DEFINITELY needs context
    for {
        processItem()
    }
    
    // ❌ Loop with unknown count - needs context
    for item := range channel {  // Channel might never close
        process(item)
    }
    
    // ✅ Finite, known loop - might be OK
    for i := 0; i < 100; i++ {
        processItem()  // Will definitely end
    }
}

🎯 PRACTICAL EXERCISE: Analyze Your Code
Let's analyze your worker pool code section by section: 
package main

import (
    "fmt"
    "sync"
    "time"
)

// ⭐ ANALYSIS POINT 1: Worker function signature
func worker(id int, jobsChan <-chan int, resultChan chan<- Result, wg *sync.WaitGroup) {
    // This function:
    // 1. Runs in a goroutine ✅ (needs context)
    // 2. Has a loop ✅ (needs context)
    // 3. Has time.Sleep ✅ (needs context)
    // 4. Blocks on channels ✅ (needs context)
    
    defer wg.Done()
    for job := range jobsChan {  // ⭐ BLOCKING POINT
        fmt.Printf("Worker %d started job %d\n", id, job)
        time.Sleep(time.Second)  // ⭐ BLOCKING POINT
        fmt.Printf("Worker %d finished %d job\n", id, job)

        resultChan <- Result{    // ⭐ BLOCKING POINT
            WorkerId: id,
            JobID:    job,
            Output:   job * 2,
        }
    }
    fmt.Println("Working shutting down")
}

📍 CONTEXT PLACEMENT RULES
Rule 1: Start at the Top
// ✅ Start context at the highest appropriate level
func main() {
    // Level 1: Main function
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    
    processEverything(ctx)  // Pass down
}

// ❌ Don't create context deep inside
func worker() {
    ctx, cancel := context.WithCancel(context.Background())
    // Too deep! Can't control from main
}

Rule 2: Follow the Chain
// Context should flow through the call chain
func processOrder(ctx context.Context, orderID string) {
    // Pass ctx to ALL functions you call
    user := getUser(ctx, orderID)           // ✅
    inventory := checkInventory(ctx, orderID) // ✅
    go processPayment(ctx, orderID)         // ✅
    go sendNotification(ctx, user.Email)    // ✅
}

Rule 3: One Level, One Context
// Each logical level can have its own timeout
func processBatch(ctx context.Context) {
    // Parent timeout: 5 minutes
    ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
    defer cancel()
    
    for _, item := range items {
        // Child timeout: 30 seconds per item
        itemCtx, itemCancel := context.WithTimeout(ctx, 30*time.Second)
        go processItem(itemCtx, item)  // Each gets own timeout
        defer itemCancel()
    }
}

📋 CHECKLIST: Where to Add Context
Mark ✅ if your code has these patterns:

Function Level
1. Function starts goroutines ✅ (your worker does)
2. Function calls other async functions
3. Function has a loop that might run indefinitely ✅
4. Function performs I/O operations

Operation Level
1. Network calls (HTTP, gRPC, TCP)
2. Database queries
3. File operations (read/write large files)
4. External API calls
5. Expensive computations (> 100ms)

Control Flow
1. select statements with multiple channels ✅
2. for loops without fixed iteration count ✅
3. range over channels that might not close ✅
4. Operations with time.After() or time.Sleep() ✅

💡 SIMPLE RULE OF THUMB:
Add context parameter to ANY function that:

1. Starts with go (goroutine) ✅
2. Contains for loop without fixed limit ✅
3. Has time.Sleep() or time.After() ✅
4. Reads/writes to channels ✅
5. Calls other functions that take context