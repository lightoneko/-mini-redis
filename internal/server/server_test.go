package server

import (
	"bufio"
	"bytes"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"mini-redis/internal/resp"
)

func startTestServer(t *testing.T, h Handler) (addr string, stop func()) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("net.Listen failed: %v", err)
	}
	srv := NewServer(ln.Addr().String(), h)
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = srv.Serve(ln)
	}()
	return ln.Addr().String(), func() {
		_ = ln.Close()
		<-done
	}
}

func testPingEchoHandler(args [][]byte) resp.Value {
	cmd := strings.ToUpper(string(args[0]))
	switch cmd {
	case "PING":
		if len(args) == 1 {
			return resp.Value{Type: resp.SimpleString, Bulk: []byte("PONG")}
		}
		if len(args) == 2 {
			return resp.Value{Type: resp.BulkString, Bulk: args[1]}
		}
		return resp.Value{Type: resp.Error, Bulk: []byte("ERR wrong number of arguments for 'ping' command")}
	case "ECHO":
		if len(args) == 2 {
			return resp.Value{Type: resp.BulkString, Bulk: args[1]}
		}
		return resp.Value{Type: resp.Error, Bulk: []byte("ERR wrong number of arguments for 'echo' command")}
	default:
		return resp.Value{Type: resp.Error, Bulk: []byte("ERR unknown command")}
	}
}

func sendCmd(t *testing.T, conn net.Conn, r *bufio.Reader, parts ...string) resp.Value {
	t.Helper()
	elems := make([]resp.Value, len(parts))
	for i, p := range parts {
		elems[i] = resp.Value{Type: resp.BulkString, Bulk: []byte(p)}
	}
	if err := resp.WriteValue(conn, resp.Value{Type: resp.Array, Array: elems}); err != nil {
		t.Fatalf("write cmd %v failed: %v", parts, err)
	}
	v, err := resp.ReadValue(r)
	if err != nil {
		t.Fatalf("read reply for %v failed: %v", parts, err)
	}
	return v
}

func TestServerMultiCommandsOnSingleConn(t *testing.T) {
	addr, stop := startTestServer(t, testPingEchoHandler)
	defer stop()

	conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(3 * time.Second))
	r := bufio.NewReader(conn)

	got := sendCmd(t, conn, r, "PING")
	if got.Type != resp.SimpleString || string(got.Bulk) != "PONG" {
		t.Fatalf("PING = %+v, want SimpleString(PONG)", got)
	}

	got = sendCmd(t, conn, r, "ping", "hello")
	if got.Type != resp.BulkString || string(got.Bulk) != "hello" {
		t.Fatalf("ping hello = %+v, want BulkString(hello)", got)
	}

	got = sendCmd(t, conn, r, "ECHO", "a\r\nb")
	if got.Type != resp.BulkString || !bytes.Equal(got.Bulk, []byte("a\r\nb")) {
		t.Fatalf("ECHO binary = %+v, want BulkString(a\\r\\nb)", got)
	}
}

func TestServerBadFramesDoNotCallHandlerOrCrash(t *testing.T) {
	var handlerCalls atomic.Int64
	addr, stop := startTestServer(t, func(args [][]byte) resp.Value {
		handlerCalls.Add(1)
		if len(args) == 0 {
			t.Errorf("handler invoked with empty args")
		}
		return testPingEchoHandler(args)
	})
	defer stop()

	badFrames := []struct {
		name      string
		raw       string
		wantReply bool
	}{
		{"empty_array", "*0\r\n", true},
		{"null_array", "*-1\r\n", true},
		{"bare_bulk_string", "$4\r\nPING\r\n", true},
		{"array_with_null_elem", "*1\r\n$-1\r\n", true},
		{"nested_array", "*1\r\n*1\r\n$4\r\nPING\r\n", true},
		{"invalid_syntax", "?garbage\r\n", false},
	}

	for _, tc := range badFrames {
		t.Run(tc.name, func(t *testing.T) {
			conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
			if err != nil {
				t.Fatalf("dial failed: %v", err)
			}
			defer conn.Close()
			_ = conn.SetDeadline(time.Now().Add(2 * time.Second))

			if _, err := conn.Write([]byte(tc.raw)); err != nil {
				t.Fatalf("write failed: %v", err)
			}
			if tc.wantReply {
				reply, err := resp.ReadValue(bufio.NewReader(conn))
				if err != nil {
					t.Fatalf("expected RESP Error reply for %q, got err: %v", tc.raw, err)
				}
				if reply.Type != resp.Error {
					t.Fatalf("reply type = %q, want Error (reply=%+v)", reply.Type, reply)
				}
			}
		})
	}

	if calls := handlerCalls.Load(); calls != 0 {
		t.Fatalf("handler was called %d times on bad frames, want 0", calls)
	}

	// Server must still be alive for healthy clients.
	conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		t.Fatalf("dial healthy client failed: %v", err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(2 * time.Second))
	got := sendCmd(t, conn, bufio.NewReader(conn), "PING")
	if got.Type != resp.SimpleString || string(got.Bulk) != "PONG" {
		t.Fatalf("healthy client PING = %+v, want SimpleString(PONG)", got)
	}
}

func TestServerConcurrentClients(t *testing.T) {
	addr, stop := startTestServer(t, testPingEchoHandler)
	defer stop()

	const clients = 10
	const perClient = 20
	var wg sync.WaitGroup
	wg.Add(clients)

	for range clients {
		go func() {
			defer wg.Done()
			conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
			if err != nil {
				t.Errorf("dial failed: %v", err)
				return
			}
			defer conn.Close()
			_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
			r := bufio.NewReader(conn)
			for range perClient {
				req := resp.Value{
					Type: resp.Array,
					Array: []resp.Value{
						{Type: resp.BulkString, Bulk: []byte("ECHO")},
						{Type: resp.BulkString, Bulk: []byte("concurrent")},
					},
				}
				if err := resp.WriteValue(conn, req); err != nil {
					t.Errorf("write ECHO failed: %v", err)
					return
				}
				got, err := resp.ReadValue(r)
				if err != nil {
					t.Errorf("read ECHO reply failed: %v", err)
					return
				}
				if got.Type != resp.BulkString || string(got.Bulk) != "concurrent" {
					t.Errorf("ECHO = %+v, want BulkString(concurrent)", got)
					return
				}
			}
		}()
	}
	wg.Wait()
}
