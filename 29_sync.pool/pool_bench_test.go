package benchmark

import (
	"bytes"
	"sync"
	"testing"
)

var pool = sync.Pool{
	New: func() any {
		return new(bytes.Buffer)
	},
}

// ✅ WITHOUT Pool: allocates new buffer every iteration
func BenchmarkWithoutPool(b *testing.B) {
	for i := 0; i < b.N; i++ {
		buf := new(bytes.Buffer)
		buf.WriteString("hello world")
		_ = buf.String()
	}
}

// ✅ WITH Pool: reuses same buffer
func BenchmarkWithPool(b *testing.B) {
	for i := 0; i < b.N; i++ {
		buf := pool.Get().(*bytes.Buffer)
		buf.Reset()

		buf.WriteString("hello world")
		_ = buf.String()

		pool.Put(buf)
	}
}
