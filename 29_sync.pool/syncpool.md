1. What is sync.Pool in Go?

sync.Pool is a built-in object cache used to temporarily store and reuse allocated objects, so Go doesn't need to allocate them again and again.

It is mainly used to reduce GC (Garbage Collector) pressure and improve performance.

2. Why sync.Pool is required in Go?

In Go, frequent allocations like:
    ✅ make([]byte, 1024)
    ✅ new(bytes.Buffer)
    ✅ new(MyStruct)

inside loops / HTTP requests / goroutines
create many short-lived objects, which increases:

✅ memory allocations
✅ GC cycles (GC becomes slow under load)
✅ CPU usage
So sync.Pool solves this by reusing objects instead of allocating new ones.

3. How sync.Pool works (Simple idea)

Get() → take object from pool (if empty → create new)
Put() → return object back to pool for reuse
💡 Objects in pool are not guaranteed to stay forever.
GC can clear them anytime.

4. Best Real Use Case: Reuse bytes.Buffer in API/HTTP server

❌ Without Pool (creates new buffer every request)
buf := new(bytes.Buffer)
buf.WriteString("hello")

✅ With Pool (reuse buffer)
var bufPool = sync.Pool{
    New: func() any {
        return new(bytes.Buffer)
    },
}

func handler() {
    buf := bufPool.Get().(*bytes.Buffer)
    buf.Reset() // important
    defer bufPool.Put(buf)

    buf.WriteString("hello from pool")
    _ = buf.String()
}

✅ Fast
✅ less allocations
✅ less GC load

✅ Another Use Case: Reusing []byte buffers (JSON / encoding / network)

var bytePool = sync.Pool{
    New: func() any {
        b := make([]byte, 0, 1024)
        return &b
    },
}

func process() {
    b := bytePool.Get().(*[]byte)
    *b = (*b)[:0] // reset
    defer bytePool.Put(b)

    *b = append(*b, 'H', 'i')
}

5. When to use sync.Pool

Use it when objects are:
✅ frequently created
✅ short lived
✅ used repeatedly
✅ allocation cost is high / GC becomes heavy

Example:
HTTP servers (per request buffers)
JSON encoding/decoding
temporary objects in high throughput systems


❌ When NOT to use sync.Pool

🚫 for long-term storage
🚫 for objects with ownership confusion
🚫 if object creation is cheap and not frequent


⭐ Key Point Summary

✅ sync.Pool = temporary reusable object cache
✅ required to reduce GC pressure
✅ improves performance in high-load apps
✅ best for buffers, structs, temporary allocations