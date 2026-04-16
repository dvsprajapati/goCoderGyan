Interview Style Explanation (Short)

sync.Cond is used for goroutine coordination when threads must wait for a shared condition. It avoids busy waiting by putting goroutines to sleep until Signal() or Broadcast() is called. It is commonly used in producer-consumer, worker pools, and resource waiting scenarios.

sync.Cond in Go is a condition variable used for goroutine coordination — when goroutines must wait for some condition to become true before continuing.

It is usually used with a mutex (sync.Mutex).

🧠 Why sync.Cond?

Sometimes:
    1. Goroutine must wait until something happens (queue not empty, resource ready, state changed)
    2. Busy waiting (for {} loop) wastes CPU ❌
    3. Channels don't fit well when you need broadcast / multiple waiters
👉 sync.Cond solves this.

Core Methods:

Method	    Meaning
=====================================================================
Wait()	    Sleep until signal received (releases lock while waiting)
Signal()	Wake one waiting goroutine
Broadcast()	Wake all waiting goroutines


sync.Cond vs Channel:
Feature	          sync.Cond	    Channel
============================================
Wake one	        ✅	        ⚠️ tricky
Wake all	        ✅Broadcast	❌
Condition wait	    ✅	        ❌
Simple signaling	❌	        ✅
Data transfer	    ❌	        ✅

👉 Use channel for communication,
👉 Use sync.Cond for coordination / condition waiting

Real World Use Cases:

1. Worker Pool Waiting for Jobs
Workers sleep until job arrives.

2. Bounded Buffer / Queue
Consumer waits when queue empty, producer waits when full.

3. Cache Warmup / Initialization Barrier
Multiple goroutines wait until data loaded.

4. Connection Pool
Wait until connection becomes free.

5. Graceful Shutdown Notification
Broadcast to wake all goroutines.