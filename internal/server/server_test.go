package server

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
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

func TestServerPipelineBatch100(t *testing.T) {
	addr, stop := startTestServer(t, testPingEchoHandler)
	defer stop()

	conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))

	const n = 100
	w := bufio.NewWriter(conn)
	for i := range n {
		req := resp.Value{
			Type: resp.Array,
			Array: []resp.Value{
				{Type: resp.BulkString, Bulk: []byte("ECHO")},
				{Type: resp.BulkString, Bulk: []byte(fmt.Sprintf("msg-%d", i))},
			},
		}
		if err := resp.WriteValue(w, req); err != nil {
			t.Fatalf("pipeline write #%d failed: %v", i, err)
		}
	}
	if err := w.Flush(); err != nil {
		t.Fatalf("pipeline flush failed: %v", err)
	}

	r := bufio.NewReader(conn)
	for i := range n {
		got, err := resp.ReadValue(r)
		if err != nil {
			t.Fatalf("pipeline read #%d failed: %v", i, err)
		}
		want := fmt.Sprintf("msg-%d", i)
		if got.Type != resp.BulkString || string(got.Bulk) != want {
			t.Fatalf("pipeline reply #%d = %+v, want BulkString(%q)", i, got, want)
		}
	}
}

func TestServerIdleTimeout(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("net.Listen failed: %v", err)
	}
	srv := NewServer(ln.Addr().String(), testPingEchoHandler)
	srv.IdleTimeout = 120 * time.Millisecond
	serveDone := make(chan struct{})
	go func() {
		defer close(serveDone)
		_ = srv.Serve(ln)
	}()
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
		<-serveDone
	}()

	t.Run("active_conn_refreshes_deadline", func(t *testing.T) {
		conn, err := net.DialTimeout("tcp", ln.Addr().String(), 2*time.Second)
		if err != nil {
			t.Fatalf("dial failed: %v", err)
		}
		defer conn.Close()
		r := bufio.NewReader(conn)
		// 4 PINGs * 45ms = 180ms > 120ms idle timeout: must stay alive.
		for i := range 4 {
			if i > 0 {
				time.Sleep(45 * time.Millisecond)
			}
			_ = conn.SetDeadline(time.Now().Add(2 * time.Second))
			got := sendCmd(t, conn, r, "PING")
			if got.Type != resp.SimpleString || string(got.Bulk) != "PONG" {
				t.Fatalf("PING #%d = %+v, want PONG", i+1, got)
			}
		}
	})

	t.Run("idle_conn_is_closed_by_server", func(t *testing.T) {
		conn, err := net.DialTimeout("tcp", ln.Addr().String(), 2*time.Second)
		if err != nil {
			t.Fatalf("dial failed: %v", err)
		}
		defer conn.Close()
		r := bufio.NewReader(conn)
		_ = conn.SetDeadline(time.Now().Add(2 * time.Second))
		_ = sendCmd(t, conn, r, "PING")

		// Sit completely idle; server should close connection shortly after 120ms.
		_ = conn.SetReadDeadline(time.Now().Add(600 * time.Millisecond))
		_, err = resp.ReadValue(r)
		if !errors.Is(err, io.EOF) {
			t.Fatalf("expected server to close idle conn with io.EOF, got: %v", err)
		}
	})
}

func TestServerGracefulShutdownFinishesInFlightAndDropsIdle(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("net.Listen failed: %v", err)
	}

	inFlightStarted := make(chan struct{})
	releaseInFlight := make(chan struct{})

	srv := NewServer(ln.Addr().String(), func(args [][]byte) resp.Value {
		if strings.ToUpper(string(args[0])) == "SLOW" {
			close(inFlightStarted)
			<-releaseInFlight
			return resp.Value{Type: resp.SimpleString, Bulk: []byte("SLOW-OK")}
		}
		return testPingEchoHandler(args)
	})
	srv.IdleTimeout = 5 * time.Second

	serveErrCh := make(chan error, 1)
	go func() {
		serveErrCh <- srv.Serve(ln)
	}()

	// Client 1: starts an in-flight SLOW command.
	c1, err := net.DialTimeout("tcp", ln.Addr().String(), 2*time.Second)
	if err != nil {
		t.Fatalf("dial c1 failed: %v", err)
	}
	defer c1.Close()
	_ = c1.SetDeadline(time.Now().Add(3 * time.Second))

	// Client 2: sends PING then stays completely idle (must NOT block shutdown for 5s).
	c2, err := net.DialTimeout("tcp", ln.Addr().String(), 2*time.Second)
	if err != nil {
		t.Fatalf("dial c2 failed: %v", err)
	}
	defer c2.Close()
	_ = c2.SetDeadline(time.Now().Add(3 * time.Second))
	_ = sendCmd(t, c2, bufio.NewReader(c2), "PING")

	// Fire SLOW on c1 and wait until handler is actively executing it.
	slowReq := resp.Value{
		Type:  resp.Array,
		Array: []resp.Value{{Type: resp.BulkString, Bulk: []byte("SLOW")}},
	}
	if err := resp.WriteValue(c1, slowReq); err != nil {
		t.Fatalf("write SLOW failed: %v", err)
	}
	<-inFlightStarted

	// Trigger Shutdown while c1 is in-flight and c2 is idle.
	shutdownErrCh := make(chan error, 1)
	start := time.Now()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		shutdownErrCh <- srv.Shutdown(ctx)
	}()

	// Give Shutdown a moment to close listener & mark closed, then release c1's handler.
	time.Sleep(60 * time.Millisecond)
	close(releaseInFlight)

	// Client 1 must still receive the complete SLOW-OK response.
	reply, err := resp.ReadValue(bufio.NewReader(c1))
	if err != nil {
		t.Fatalf("c1 failed to receive in-flight reply during Shutdown: %v", err)
	}
	if reply.Type != resp.SimpleString || string(reply.Bulk) != "SLOW-OK" {
		t.Fatalf("c1 reply = %+v, want SimpleString(SLOW-OK)", reply)
	}

	// Shutdown must finish quickly (not wait 5s for idle c2).
	if err := <-shutdownErrCh; err != nil {
		t.Fatalf("Shutdown returned err = %v, want nil", err)
	}
	if elapsed := time.Since(start); elapsed > 1*time.Second {
		t.Fatalf("Shutdown took %v, likely blocked waiting on idle client c2", elapsed)
	}

	if err := <-serveErrCh; !errors.Is(err, ErrServerClosed) {
		t.Fatalf("Serve returned %v, want ErrServerClosed", err)
	}
}

func TestServerShutdownTimeoutForcesClose(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("net.Listen failed: %v", err)
	}

	stuckStarted := make(chan struct{})
	releaseStuck := make(chan struct{})
	defer close(releaseStuck)

	srv := NewServer(ln.Addr().String(), func(args [][]byte) resp.Value {
		close(stuckStarted)
		<-releaseStuck
		return resp.Value{Type: resp.SimpleString, Bulk: []byte("OK")}
	})

	serveDone := make(chan struct{})
	go func() {
		defer close(serveDone)
		_ = srv.Serve(ln)
	}()

	c, err := net.DialTimeout("tcp", ln.Addr().String(), 2*time.Second)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	defer c.Close()

	req := resp.Value{
		Type:  resp.Array,
		Array: []resp.Value{{Type: resp.BulkString, Bulk: []byte("PING")}},
	}
	if err := resp.WriteValue(c, req); err != nil {
		t.Fatalf("write failed: %v", err)
	}
	<-stuckStarted

	ctx, cancel := context.WithTimeout(context.Background(), 80*time.Millisecond)
	defer cancel()
	err = srv.Shutdown(ctx)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Shutdown timeout err = %v, want context.DeadlineExceeded", err)
	}
	<-serveDone
}

func TestServerListenAndServeAndShutdown(t *testing.T) {
	// Reserve and release an ephemeral port so ListenAndServe binds cleanly.
	probe, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("probe listen failed: %v", err)
	}
	addr := probe.Addr().String()
	_ = probe.Close()

	srv := NewServer(addr, testPingEchoHandler)
	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.ListenAndServe()
	}()

	// Wait briefly for ListenAndServe to bind and verify PING works.
	var conn net.Conn
	for range 20 {
		conn, err = net.DialTimeout("tcp", addr, 200*time.Millisecond)
		if err == nil {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if err != nil {
		t.Fatalf("could not connect to ListenAndServe(%s): %v", addr, err)
	}
	_ = conn.SetDeadline(time.Now().Add(2 * time.Second))
	got := sendCmd(t, conn, bufio.NewReader(conn), "PING")
	if got.Type != resp.SimpleString || string(got.Bulk) != "PONG" {
		t.Fatalf("PING = %+v, want PONG", got)
	}
	_ = conn.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown failed: %v", err)
	}
	if err := <-errCh; !errors.Is(err, ErrServerClosed) {
		t.Fatalf("ListenAndServe returned %v, want ErrServerClosed", err)
	}
}
