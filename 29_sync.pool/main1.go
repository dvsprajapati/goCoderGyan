// 1) Without sync.Pool (New allocation every request)

// package main

// import (
// 	"bytes"
// 	"fmt"
// )

// func buildResponse(name string) string {
// 	// new allocation every time
// 	buf := new(bytes.Buffer)

// 	buf.WriteString("Hello ")
// 	buf.WriteString(name)
// 	buf.WriteString("!")

// 	return buf.String()
// }

// func main() {
// 	fmt.Println(buildResponse("Divyesh"))
// }

// ❌ Problem here

// If buildResponse() is called लाखों times (like in HTTP server),
// it creates new buffer objects repeatedly → more allocations → more GC work.

// ✅ 2) With sync.Pool (Reuse buffer)

package main

import (
	"bytes"
	"fmt"
	"sync"
)

var bufPool = sync.Pool{
	New: func() any {
		return new(bytes.Buffer)
	},
}

func buildResponse(name string) string {
	// Get buffer from pool
	buf := bufPool.Get().(*bytes.Buffer)

	// IMPORTANT: reset before reuse
	buf.Reset() // ✅ Always Reset() before reusing Otherwise old data will remain and cause bugs.

	// Use it
	buf.WriteString("Hello ")
	buf.WriteString(name)
	buf.WriteString("!")

	// Copy result before putting back
	result := buf.String()

	// Return buffer to pool
	bufPool.Put(buf)

	return result
}

func main() {
	fmt.Println(buildResponse("Divyesh"))
}

// Now buffer is reused, so:
// ✅ fewer allocations
// ✅ lower GC pressure
// ✅ faster in high-load apps
