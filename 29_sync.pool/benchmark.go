package main

import (
	"bytes"
	"sync"
	"testing"
)

func BenchmarkWithoutPool(b *testing.B) {
	for i := 0; i < b.N; i++ {
		buf := new(bytes.Buffer)
		buf.WriteString("hello")
		_ = buf.String()
	}
}

var pool = sync.Pool{
	New: func() any {
		return new(bytes.Buffer)
	},
}

func BenchmarkWithPool(b *testing.B) {
	for i := 0; i < b.N; i++ {
		buf := pool.Get().(*bytes.Buffer)
		buf.Reset()
		buf.WriteString("hello")
		_ = buf.String()
		pool.Put(buf)
	}
}
