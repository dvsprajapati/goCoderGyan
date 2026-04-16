What is Context Package in go lang?

Context package helps you manage cancellation, timeouts, and request data across multiple function calls and goroutines.

Mainly used for:

✅ Canceling long running task (or stop goroutines) => Stop running goroutines safely.
✅ Set Timeout / deadline control => Auto cancel after a fixed time.
✅ Manage go routine safely
✅ Prevent Go routine Leak and Memory Leak
✅ Passing request values means request scoped values (like userID, traceID) 

It is provided by the package: import "context"

What is Context in go lang?
In Go, context (context.Context) is used to carry request-scoped data and to control cancellation + timeouts across goroutines and function calls.

=> Context is a tree of signal with meta data. Context can have children.
=> context.Background is Root Context or Parent Context
=> Child Context of Parent Context is context.WithCancel,context.WithTimeout,context.WithDeadline
=> if we canceled parent context then automatically canceled child context 		
=> Every context internally have 4 things
   1. Done channel. syntex: <-ctx.Done  (its closed when cancelation happened, deadline reached, timeout reached, parent context cancelled)
   2. Error() (its returns when context.Cancelled, context deadline Exceeds, nil means context still active)
   3. Deadline() 
		deadline,ok:=ctx.Deadline
		if ok true then its have deadline or if false means no deadline exists
   4. Value (context can store small size of request scoped data not send larger amount of object)
		we can send data like token,seesionId,traceId

✅ Why context is used?
When you start goroutines, DB calls, HTTP calls, etc., you must be able to say:
    => “Stop this work if client disconnected”
    => “Stop after 2 seconds”
    => “Cancel all child goroutines”

That’s what context.Context does.

✅ Most common context functions

1) context.Background()
Root context used for main program. it has no deadline. can not canceled it and it has no value
ctx := context.Background()

2) context.TODO()
Used when you don’t know what context to use yet.
ctx := context.TODO()

3) context.WithCancel()
Manually cancel context. we used it when internal resource free, Memory leaks
ctx, cancel := context.WithCancel(context.Background())
defer cancel()

4) context.WithTimeout()
Auto cancel after duration
ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
defer cancel()

5) context.WithDeadline()
Auto cancel at specific time.
ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(5*time.Second))
defer cancel()

6) context.WithValue()
passed request value
context.WithValue(context.Background(), "userId", 10)

✅ Cancellation Flow (Big Picture) 
Parent ctx 👉 If parent ctx is cancelled → ALL child contexts cancel automatically
   |
   +--> Child ctx1  (goroutine A)
   |
   +--> Child ctx2  (goroutine B)
   |
   +--> Child ctx3  (DB/API call)

✅ Cancellation Flow in Real HTTP Request   
Client Request
    |
    v
HTTP Handler (req.Context())
    |
    +--> Service Layer (ctx passed)
    |       |
    |       +--> DB Query (ctx)
    |       |
    |       +--> External API Call (ctx)
    |
    +--> Goroutine Worker (ctx)
            |
            +--> stops when ctx.Done() fires

👉 If client closes request:
✅ req.Context().Done() gets triggered
✅ DB query stops
✅ all goroutines stop

✅ full flow with API call + DB call + worker goroutines like a production microservice.






✅ Key rule (Important)
👉 Context should be passed as first parameter
func FetchUser(ctx context.Context, id int) {}

✅ cancellation using ctx.Done() means:
When a context gets cancelled (manually or because of timeout/deadline), Go closes the channel ctx.Done().

So any goroutine that is waiting like this:
<-ctx.Done()
will immediately wake up and stop its work.

✅ What is ctx.Done()?
ctx.Done() returns a read-only channel: 
Done() <-chan struct{}

✅ It becomes “ready” when:
    =>you call cancel() (from context.WithCancel)
    =>timeout happens (context.WithTimeout)
    =>deadline is reached (context.WithDeadline)
    =>parent context is cancelled

✅ Example: stop goroutine using context
func worker(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			fmt.Println("stopped:", ctx.Err())
			return
		default:
			fmt.Println("working...")
			time.Sleep(500 * time.Millisecond)
		}
	}
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	worker(ctx)
}

✅ Why it is important?

Without ctx.Done():
❌ your goroutine may keep running forever
❌ memory leaks / goroutine leaks happen
❌ background tasks keep using CPU

With ctx.Done():
✅ clean stop
✅ safe cancellation
✅ better production code (API, DB, worker jobs)

⭐ Best Practice (Interview Line)

✅ Always pass ctx downward
✅ Always check <-ctx.Done() in long operations
✅ Always defer cancel() for WithTimeout/WithCancel


Key Benefits of Context Integration:
    1. Graceful Shutdown: Workers can clean up resources before exiting
    2. Cancellation Propagation: All workers stop when context is cancelled
    3. Timeout Handling: Jobs can timeout individually
    4. Resource Cleanup: Proper cleanup even during unexpected shutdown
    5. Signal Handling: Respond to OS signals (Ctrl+C)
    6. Non-blocking Operations: All channel operations are context-aware


🎯 RULE OF THUMB - When to Add Context:
ALWAYS Add Context:
1. HTTP handlers - Already have context.Context parameter
2. Database operations - For query cancellation
3. gRPC services - Built-in context support
4. Worker pools (like your example)
5. Any network call (HTTP, gRPC, etc.)
6. File operations on large files
7. Complex calculations that could hang

You Can SKIP Context:
1. Simple utility functions that finish quickly
2. One-time initialization at startup
3. Stateless transformations with guaranteed completion time
4. Channel forwarding (just for msg := range in { out <- msg })
5. Atomic operations that complete in microseconds