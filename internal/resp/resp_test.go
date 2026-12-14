package resp

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

func assertValueEqual(t *testing.T, got, want Value) {
	t.Helper()
	if got.Type != want.Type {
		t.Fatalf("Type = %q, want %q (got=%+v)", got.Type, want.Type, got)
	}
	if got.IsNull != want.IsNull {
		t.Fatalf("IsNull = %v, want %v (got=%+v)", got.IsNull, want.IsNull, got)
	}
	switch want.Type {
	case SimpleString, Error, BulkString:
		if !want.IsNull && !bytes.Equal(got.Bulk, want.Bulk) {
			t.Fatalf("Bulk = %q, want %q", got.Bulk, want.Bulk)
		}
	case Integer:
		if got.Int != want.Int {
			t.Fatalf("Int = %d, want %d", got.Int, want.Int)
		}
	case Array:
		if !want.IsNull {
			if len(got.Array) != len(want.Array) {
				t.Fatalf("len(Array) = %d, want %d (got=%+v)", len(got.Array), len(want.Array), got.Array)
			}
			for i := range want.Array {
				assertValueEqual(t, got.Array[i], want.Array[i])
			}
		}
	}
}

func TestReadValueValid(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  Value
	}{
		{
			name:  "simple_string_pong",
			input: "+PONG\r\n",
			want:  Value{Type: SimpleString, Bulk: []byte("PONG")},
		},
		{
			name:  "simple_string_empty",
			input: "+\r\n",
			want:  Value{Type: SimpleString, Bulk: []byte("")},
		},
		{
			name:  "error_message",
			input: "-ERR unknown command\r\n",
			want:  Value{Type: Error, Bulk: []byte("ERR unknown command")},
		},
		{
			name:  "integer_zero",
			input: ":0\r\n",
			want:  Value{Type: Integer, Int: 0},
		},
		{
			name:  "integer_negative",
			input: ":-2\r\n",
			want:  Value{Type: Integer, Int: -2},
		},
		{
			name:  "integer_max_int64",
			input: ":9223372036854775807\r\n",
			want:  Value{Type: Integer, Int: 9223372036854775807},
		},
		{
			name:  "bulk_string_normal",
			input: "$3\r\nbar\r\n",
			want:  Value{Type: BulkString, Bulk: []byte("bar")},
		},
		{
			name:  "bulk_string_empty_not_null",
			input: "$0\r\n\r\n",
			want:  Value{Type: BulkString, Bulk: []byte(""), IsNull: false},
		},
		{
			name:  "bulk_string_null",
			input: "$-1\r\n",
			want:  Value{Type: BulkString, IsNull: true},
		},
		{
			name:  "bulk_string_binary_safe_with_crlf_and_nul",
			input: "$6\r\na\r\nb\x00c\r\n",
			want:  Value{Type: BulkString, Bulk: []byte("a\r\nb\x00c")},
		},
		{
			name:  "array_empty_not_null",
			input: "*0\r\n",
			want:  Value{Type: Array, Array: []Value{}, IsNull: false},
		},
		{
			name:  "array_null",
			input: "*-1\r\n",
			want:  Value{Type: Array, IsNull: true},
		},
		{
			name:  "array_get_command",
			input: "*2\r\n$3\r\nGET\r\n$3\r\nfoo\r\n",
			want: Value{
				Type: Array,
				Array: []Value{
					{Type: BulkString, Bulk: []byte("GET")},
					{Type: BulkString, Bulk: []byte("foo")},
				},
			},
		},
		{
			name:  "array_nested_mixed",
			input: "*2\r\n*2\r\n:1\r\n+hi\r\n$-1\r\n",
			want: Value{
				Type: Array,
				Array: []Value{
					{
						Type: Array,
						Array: []Value{
							{Type: Integer, Int: 1},
							{Type: SimpleString, Bulk: []byte("hi")},
						},
					},
					{Type: BulkString, IsNull: true},
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := bufio.NewReader(strings.NewReader(tc.input))
			got, err := ReadValue(r)
			if err != nil {
				t.Fatalf("ReadValue(%q) unexpected error: %v", tc.input, err)
			}
			assertValueEqual(t, got, tc.want)
		})
	}
}

func TestReadValueErrorsAndTruncation(t *testing.T) {
	t.Run("clean_eof_on_empty_stream", func(t *testing.T) {
		r := bufio.NewReader(strings.NewReader(""))
		_, err := ReadValue(r)
		if !errors.Is(err, io.EOF) {
			t.Fatalf("err = %v, want io.EOF", err)
		}
	})

	truncated := []struct {
		name  string
		input string
	}{
		{"simple_string_no_crlf", "+OK"},
		{"simple_string_only_cr", "+OK\r"},
		{"error_no_crlf", "-ERR"},
		{"integer_no_crlf", ":123"},
		{"bulk_header_only", "$5\r\n"},
		{"bulk_partial_payload", "$5\r\nabc"},
		{"bulk_missing_final_lf", "$5\r\nabcde\r"},
		{"array_missing_second_element", "*2\r\n$3\r\nGET\r\n"},
	}

	for _, tc := range truncated {
		t.Run("truncated/"+tc.name, func(t *testing.T) {
			r := bufio.NewReader(strings.NewReader(tc.input))
			_, err := ReadValue(r)
			if !errors.Is(err, io.ErrUnexpectedEOF) {
				t.Fatalf("ReadValue(%q) err = %v, want io.ErrUnexpectedEOF", tc.input, err)
			}
		})
	}

	invalid := []struct {
		name  string
		input string
	}{
		{"unknown_prefix", "?hello\r\n"},
		{"simple_string_missing_cr", "+OK\n"},
		{"simple_string_letter_r_trap", "+bar\n"},
		{"simple_string_embedded_cr", "+a\rb\r\n"},
		{"error_missing_cr", "-ERR\n"},
		{"error_embedded_cr", "-ERR\rbad\r\n"},
		{"integer_missing_cr", ":123\n"},
		{"integer_non_numeric", ":abc\r\n"},
		{"integer_empty", ":\r\n"},
		{"bulk_negative_len", "$-2\r\n"},
		{"bulk_large_negative_len", "$-100\r\n"},
		{"bulk_non_numeric_len", "$abc\r\n"},
		{"bulk_too_large_oom_guard", "$999999999999\r\n"},
		{"bulk_bad_crlf_suffix", "$3\r\nbarXX"},
		{"bulk_bad_lf_suffix", "$3\r\nbar\rX"},
		{"bulk_bad_cr_suffix", "$3\r\nbarX\n"},
		{"array_negative_len", "*-2\r\n"},
		{"array_large_negative_len", "*-100\r\n"},
		{"array_non_numeric_len", "*abc\r\n"},
		{"array_too_large_oom_guard", "*999999999999\r\n"},
	}

	for _, tc := range invalid {
		t.Run("invalid/"+tc.name, func(t *testing.T) {
			r := bufio.NewReader(strings.NewReader(tc.input))
			got, err := ReadValue(r)
			if err == nil {
				t.Fatalf("ReadValue(%q) succeeded with %+v, want error", tc.input, got)
			}
			if errors.Is(err, io.EOF) {
				t.Fatalf("ReadValue(%q) returned raw io.EOF, want syntax/protocol error", tc.input)
			}
		})
	}
}

type oneByteReader struct {
	r io.Reader
}

func (o *oneByteReader) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	return o.r.Read(p[:1])
}

func TestReadValueStickyAndFragmentedPackets(t *testing.T) {
	// 3 pipelined commands concatenated together (sticky packet),
	// fed 1 byte at a time (extreme half-packet fragmentation) through a tiny 16-byte buffer.
	stream := "*1\r\n$4\r\nPING\r\n" +
		"*3\r\n$3\r\nSET\r\n$1\r\nk\r\n$4\r\na\r\nb\r\n" +
		"*2\r\n$3\r\nGET\r\n$1\r\nk\r\n"

	wants := []Value{
		{
			Type:  Array,
			Array: []Value{{Type: BulkString, Bulk: []byte("PING")}},
		},
		{
			Type: Array,
			Array: []Value{
				{Type: BulkString, Bulk: []byte("SET")},
				{Type: BulkString, Bulk: []byte("k")},
				{Type: BulkString, Bulk: []byte("a\r\nb")},
			},
		},
		{
			Type: Array,
			Array: []Value{
				{Type: BulkString, Bulk: []byte("GET")},
				{Type: BulkString, Bulk: []byte("k")},
			},
		},
	}

	r := bufio.NewReaderSize(&oneByteReader{r: strings.NewReader(stream)}, 16)
	for i, want := range wants {
		got, err := ReadValue(r)
		if err != nil {
			t.Fatalf("command #%d unexpected error: %v", i+1, err)
		}
		assertValueEqual(t, got, want)
	}

	if _, err := ReadValue(r); !errors.Is(err, io.EOF) {
		t.Fatalf("after 3 pipelined commands, err = %v, want io.EOF", err)
	}
}
