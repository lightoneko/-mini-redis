package resp

import (
	"bufio"
	"bytes"
	"io"
	"testing"
)

func BenchmarkWriteBulkString(b *testing.B) {
	bw := bufio.NewWriter(io.Discard)
	v := Value{Type: BulkString, Bulk: bytes.Repeat([]byte("a"), 64)}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := WriteValue(bw, v); err != nil {
			b.Fatal(err)
		}
	}
	_ = bw.Flush()
}

func BenchmarkWriteSimpleString(b *testing.B) {
	bw := bufio.NewWriter(io.Discard)
	v := Value{Type: SimpleString, Bulk: []byte("OK")}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := WriteValue(bw, v); err != nil {
			b.Fatal(err)
		}
	}
	_ = bw.Flush()
}

func BenchmarkWriteInteger(b *testing.B) {
	bw := bufio.NewWriter(io.Discard)
	v := Value{Type: Integer, Int: 123456}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := WriteValue(bw, v); err != nil {
			b.Fatal(err)
		}
	}
	_ = bw.Flush()
}

func BenchmarkReadSetCommand(b *testing.B) {
	raw := []byte("*3\r\n$3\r\nSET\r\n$16\r\nkey:000000000001\r\n$64\r\n" +
		"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\r\n")
	// Repeat into a big buffer so Reset avoids per-op overhead.
	buf := bytes.Repeat(raw, 1024)
	br := bufio.NewReader(bytes.NewReader(buf))
	idx := 0
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if idx == 1024 {
			br.Reset(bytes.NewReader(buf))
			idx = 0
		}
		if _, err := ReadValue(br); err != nil {
			b.Fatal(err)
		}
		idx++
	}
}
