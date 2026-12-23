package command

import (
	"bytes"
	"fmt"
	"sync"
	"testing"
	"time"

	"mini-redis/internal/resp"
	"mini-redis/internal/store"
)

func cmdArgs(parts ...string) [][]byte {
	out := make([][]byte, len(parts))
	for i, p := range parts {
		out[i] = []byte(p)
	}
	return out
}

func TestRouterCommandsAndArity(t *testing.T) {
	r := NewRouter(store.NewShardedStore())

	// Empty and unknown commands.
	if got := r.Execute(nil); got.Type != resp.Error {
		t.Fatalf("empty cmd = %+v, want Error", got)
	}
	if got := r.Execute(cmdArgs("NO_SUCH_CMD")); got.Type != resp.Error {
		t.Fatalf("unknown cmd = %+v, want Error", got)
	}

	// PING (case-insensitive, 0/1/2 args).
	if got := r.Execute(cmdArgs("ping")); got.Type != resp.SimpleString || string(got.Bulk) != "PONG" {
		t.Fatalf("ping = %+v, want SimpleString(PONG)", got)
	}
	if got := r.Execute(cmdArgs("PING", "hi")); got.Type != resp.BulkString || string(got.Bulk) != "hi" {
		t.Fatalf("PING hi = %+v, want BulkString(hi)", got)
	}
	if got := r.Execute(cmdArgs("PING", "a", "b")); got.Type != resp.Error {
		t.Fatalf("PING a b = %+v, want Error", got)
	}

	// ECHO.
	if got := r.Execute(cmdArgs("echo", "hello")); got.Type != resp.BulkString || string(got.Bulk) != "hello" {
		t.Fatalf("echo hello = %+v, want BulkString(hello)", got)
	}
	if got := r.Execute(cmdArgs("ECHO")); got.Type != resp.Error {
		t.Fatalf("ECHO (0 args) = %+v, want Error", got)
	}
	if got := r.Execute(cmdArgs("ECHO", "a", "b")); got.Type != resp.Error {
		t.Fatalf("ECHO (2 args) = %+v, want Error", got)
	}

	// GET missing -> Null BulkString.
	if got := r.Execute(cmdArgs("GET", "k1")); got.Type != resp.BulkString || !got.IsNull {
		t.Fatalf("GET missing = %+v, want Null BulkString", got)
	}
	if got := r.Execute(cmdArgs("GET")); got.Type != resp.Error {
		t.Fatalf("GET (0 args) = %+v, want Error", got)
	}
	if got := r.Execute(cmdArgs("GET", "a", "b")); got.Type != resp.Error {
		t.Fatalf("GET (2 args) = %+v, want Error", got)
	}

	// SET & GET (normal + empty string non-null + binary).
	if got := r.Execute(cmdArgs("set", "k1", "v1")); got.Type != resp.SimpleString || string(got.Bulk) != "OK" {
		t.Fatalf("set k1 v1 = %+v, want SimpleString(OK)", got)
	}
	if got := r.Execute(cmdArgs("get", "k1")); got.Type != resp.BulkString || got.IsNull || string(got.Bulk) != "v1" {
		t.Fatalf("get k1 = %+v, want BulkString(v1)", got)
	}
	if got := r.Execute(cmdArgs("SET", "empty", "")); got.Type != resp.SimpleString || string(got.Bulk) != "OK" {
		t.Fatalf("SET empty = %+v, want OK", got)
	}
	if got := r.Execute(cmdArgs("GET", "empty")); got.Type != resp.BulkString || got.IsNull || len(got.Bulk) != 0 {
		t.Fatalf("GET empty = %+v, want non-null empty BulkString", got)
	}
	if got := r.Execute(cmdArgs("SET", "bin", "a\r\nb\x00c")); got.Type != resp.SimpleString {
		t.Fatalf("SET bin = %+v, want OK", got)
	}
	if got := r.Execute(cmdArgs("GET", "bin")); got.Type != resp.BulkString || !bytes.Equal(got.Bulk, []byte("a\r\nb\x00c")) {
		t.Fatalf("GET bin = %+v, want binary bytes", got)
	}
	if got := r.Execute(cmdArgs("SET", "onlykey")); got.Type != resp.Error {
		t.Fatalf("SET (1 arg) = %+v, want Error", got)
	}
	if got := r.Execute(cmdArgs("SET", "k", "v", "extra")); got.Type != resp.Error {
		t.Fatalf("SET (3 args) = %+v, want Error", got)
	}

	// EXISTS.
	if got := r.Execute(cmdArgs("EXISTS")); got.Type != resp.Error {
		t.Fatalf("EXISTS (0 args) = %+v, want Error", got)
	}
	if got := r.Execute(cmdArgs("EXISTS", "k1", "k1", "empty", "nope")); got.Type != resp.Integer || got.Int != 3 {
		t.Fatalf("EXISTS = %+v, want Integer(3)", got)
	}

	// DEL.
	if got := r.Execute(cmdArgs("DEL")); got.Type != resp.Error {
		t.Fatalf("DEL (0 args) = %+v, want Error", got)
	}
	if got := r.Execute(cmdArgs("DEL", "k1", "k1", "nope")); got.Type != resp.Integer || got.Int != 1 {
		t.Fatalf("DEL = %+v, want Integer(1)", got)
	}
	if got := r.Execute(cmdArgs("GET", "k1")); got.Type != resp.BulkString || !got.IsNull {
		t.Fatalf("GET k1 after DEL = %+v, want Null BulkString", got)
	}

	// Auxiliary commands for redis-cli and redis-benchmark.
	if got := r.Execute(cmdArgs("COMMAND", "DOCS")); got.Type != resp.Array || got.IsNull {
		t.Fatalf("COMMAND DOCS = %+v, want empty Array", got)
	}
	if got := r.Execute(cmdArgs("CLIENT", "SETINFO", "lib-name", "test")); got.Type != resp.SimpleString || string(got.Bulk) != "OK" {
		t.Fatalf("CLIENT SETINFO = %+v, want OK", got)
	}
	if got := r.Execute(cmdArgs("CONFIG", "GET", "save")); got.Type != resp.Array || got.IsNull {
		t.Fatalf("CONFIG GET save = %+v, want empty Array", got)
	}
}

func TestRouterConcurrentExecute(t *testing.T) {
	r := NewRouter(store.NewShardedStore())
	const workers = 12
	const ops = 150

	var wg sync.WaitGroup
	wg.Add(workers)
	for w := range workers {
		go func(id int) {
			defer wg.Done()
			for i := range ops {
				k := fmt.Sprintf("key:%d", i%10)
				v := fmt.Sprintf("val:%d:%d", id, i)
				if got := r.Execute(cmdArgs("SET", k, v)); got.Type != resp.SimpleString {
					t.Errorf("SET failed: %+v", got)
					return
				}
				_ = r.Execute(cmdArgs("GET", k))
				_ = r.Execute(cmdArgs("EXISTS", k))
				if i%4 == 0 {
					_ = r.Execute(cmdArgs("DEL", k))
				}
			}
		}(w)
	}
	wg.Wait()
}

func TestRouterTTLCommands(t *testing.T) {
	r := NewRouter(store.NewShardedStore())

	// Missing key TTL/PTTL/EXPIRE/PEXPIRE/PERSIST.
	if got := r.Execute(cmdArgs("TTL", "miss")); got.Type != resp.Integer || got.Int != -2 {
		t.Fatalf("TTL miss = %+v, want -2", got)
	}
	if got := r.Execute(cmdArgs("PTTL", "miss")); got.Type != resp.Integer || got.Int != -2 {
		t.Fatalf("PTTL miss = %+v, want -2", got)
	}
	if got := r.Execute(cmdArgs("EXPIRE", "miss", "10")); got.Type != resp.Integer || got.Int != 0 {
		t.Fatalf("EXPIRE miss = %+v, want 0", got)
	}
	if got := r.Execute(cmdArgs("PEXPIRE", "miss", "1000")); got.Type != resp.Integer || got.Int != 0 {
		t.Fatalf("PEXPIRE miss = %+v, want 0", got)
	}
	if got := r.Execute(cmdArgs("PERSIST", "miss")); got.Type != resp.Integer || got.Int != 0 {
		t.Fatalf("PERSIST miss = %+v, want 0", got)
	}

	// Arity and syntax errors must never panic.
	errCases := [][]string{
		{"SET", "k", "v", "EX"},
		{"SET", "k", "v", "EX", "0"},
		{"SET", "k", "v", "EX", "-5"},
		{"SET", "k", "v", "PX", "0"},
		{"SET", "k", "v", "PX", "-1"},
		{"SET", "k", "v", "EX", "abc"},
		{"SET", "k", "v", "EX", "9223372036854775807"},
		{"SET", "k", "v", "BOGUS", "10"},
		{"EXPIRE"},
		{"EXPIRE", "k"},
		{"EXPIRE", "k", "1", "2"},
		{"EXPIRE", "k", "abc"},
		{"PEXPIRE"},
		{"PEXPIRE", "k"},
		{"PEXPIRE", "k", "abc"},
		{"TTL"},
		{"TTL", "a", "b"},
		{"PTTL"},
		{"PTTL", "a", "b"},
		{"PERSIST"},
		{"PERSIST", "a", "b"},
	}
	for _, args := range errCases {
		if got := r.Execute(cmdArgs(args...)); got.Type != resp.Error {
			t.Fatalf("%v = %+v, want Error", args, got)
		}
	}

	// SET with EX/PX (case-insensitive) + overwrite clears TTL.
	if got := r.Execute(cmdArgs("SET", "k1", "v1", "ex", "10")); got.Type != resp.SimpleString || string(got.Bulk) != "OK" {
		t.Fatalf("SET k1 ex 10 = %+v, want OK", got)
	}
	if got := r.Execute(cmdArgs("TTL", "k1")); got.Type != resp.Integer || got.Int < 9 || got.Int > 10 {
		t.Fatalf("TTL k1 = %+v, want 9..10", got)
	}
	if got := r.Execute(cmdArgs("PTTL", "k1")); got.Type != resp.Integer || got.Int <= 8000 || got.Int > 10000 {
		t.Fatalf("PTTL k1 = %+v, want (8000, 10000]", got)
	}
	if got := r.Execute(cmdArgs("SET", "k1", "v2")); got.Type != resp.SimpleString {
		t.Fatalf("SET overwrite = %+v, want OK", got)
	}
	if got := r.Execute(cmdArgs("TTL", "k1")); got.Type != resp.Integer || got.Int != -1 {
		t.Fatalf("TTL after overwrite = %+v, want -1", got)
	}
	if got := r.Execute(cmdArgs("PERSIST", "k1")); got.Type != resp.Integer || got.Int != 0 {
		t.Fatalf("PERSIST permanent key = %+v, want 0", got)
	}

	// EXPIRE + PERSIST + non-positive EXPIRE/PEXPIRE immediate deletion.
	if got := r.Execute(cmdArgs("EXPIRE", "k1", "5")); got.Type != resp.Integer || got.Int != 1 {
		t.Fatalf("EXPIRE k1 5 = %+v, want 1", got)
	}
	if got := r.Execute(cmdArgs("PERSIST", "k1")); got.Type != resp.Integer || got.Int != 1 {
		t.Fatalf("PERSIST k1 = %+v, want 1", got)
	}
	if got := r.Execute(cmdArgs("EXPIRE", "k1", "0")); got.Type != resp.Integer || got.Int != 1 {
		t.Fatalf("EXPIRE k1 0 = %+v, want 1", got)
	}
	if got := r.Execute(cmdArgs("GET", "k1")); got.Type != resp.BulkString || !got.IsNull {
		t.Fatalf("GET k1 after EXPIRE 0 = %+v, want Null", got)
	}

	_ = r.Execute(cmdArgs("SET", "k2", "v2"))
	if got := r.Execute(cmdArgs("PEXPIRE", "k2", "-5")); got.Type != resp.Integer || got.Int != 1 {
		t.Fatalf("PEXPIRE k2 -5 = %+v, want 1", got)
	}
	if got := r.Execute(cmdArgs("PTTL", "k2")); got.Type != resp.Integer || got.Int != -2 {
		t.Fatalf("PTTL k2 after PEXPIRE -5 = %+v, want -2", got)
	}

	// Actual expiration via SET PX.
	if got := r.Execute(cmdArgs("SET", "short", "v", "px", "40")); got.Type != resp.SimpleString {
		t.Fatalf("SET short px 40 = %+v, want OK", got)
	}
	time.Sleep(70 * time.Millisecond)
	if got := r.Execute(cmdArgs("GET", "short")); got.Type != resp.BulkString || !got.IsNull {
		t.Fatalf("GET expired short = %+v, want Null", got)
	}
	if got := r.Execute(cmdArgs("TTL", "short")); got.Type != resp.Integer || got.Int != -2 {
		t.Fatalf("TTL expired short = %+v, want -2", got)
	}
}
