package server_test

import (
	"bufio"
	"bytes"
	"fmt"
	"net"
	"os"
	"testing"
	"time"

	"mini-redis/internal/command"
	"mini-redis/internal/resp"
	"mini-redis/internal/server"
	"mini-redis/internal/store"
)

type diffClient struct {
	name string
	conn net.Conn
	r    *bufio.Reader
	w    *bufio.Writer
}

func newDiffClient(t *testing.T, name, addr string) *diffClient {
	t.Helper()
	conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		t.Fatalf("dial %s (%s) failed: %v", name, addr, err)
	}
	return &diffClient{
		name: name,
		conn: conn,
		r:    bufio.NewReader(conn),
		w:    bufio.NewWriter(conn),
	}
}

func (c *diffClient) close() {
	_ = c.conn.Close()
}

func encodeCommand(args []string) resp.Value {
	elems := make([]resp.Value, len(args))
	for i, a := range args {
		elems[i] = resp.Value{Type: resp.BulkString, Bulk: []byte(a)}
	}
	return resp.Value{Type: resp.Array, Array: elems}
}

func (c *diffClient) do(t *testing.T, args []string) resp.Value {
	t.Helper()
	_ = c.conn.SetDeadline(time.Now().Add(3 * time.Second))
	if err := resp.WriteValue(c.w, encodeCommand(args)); err != nil {
		t.Fatalf("[%s] write %q failed: %v", c.name, args, err)
	}
	if err := c.w.Flush(); err != nil {
		t.Fatalf("[%s] flush %q failed: %v", c.name, args, err)
	}
	v, err := resp.ReadValue(c.r)
	if err != nil {
		t.Fatalf("[%s] read reply for %q failed: %v", c.name, args, err)
	}
	return v
}

func (c *diffClient) doPipeline(t *testing.T, batch [][]string) []resp.Value {
	t.Helper()
	_ = c.conn.SetDeadline(time.Now().Add(3 * time.Second))
	for _, args := range batch {
		if err := resp.WriteValue(c.w, encodeCommand(args)); err != nil {
			t.Fatalf("[%s] pipeline write %q failed: %v", c.name, args, err)
		}
	}
	if err := c.w.Flush(); err != nil {
		t.Fatalf("[%s] pipeline flush failed: %v", c.name, err)
	}
	out := make([]resp.Value, len(batch))
	for i := range batch {
		v, err := resp.ReadValue(c.r)
		if err != nil {
			t.Fatalf("[%s] pipeline read #%d failed: %v", c.name, i+1, err)
		}
		out[i] = v
	}
	return out
}

func formatRespValue(v resp.Value) string {
	switch v.Type {
	case resp.SimpleString:
		return fmt.Sprintf("SimpleString(%q)", string(v.Bulk))
	case resp.Error:
		return fmt.Sprintf("Error(%q)", string(v.Bulk))
	case resp.Integer:
		return fmt.Sprintf("Integer(%d)", v.Int)
	case resp.BulkString:
		if v.IsNull {
			return "BulkString(NULL)"
		}
		return fmt.Sprintf("BulkString(%q)", string(v.Bulk))
	case resp.Array:
		if v.IsNull {
			return "Array(NULL)"
		}
		return fmt.Sprintf("Array(len=%d)", len(v.Array))
	default:
		return fmt.Sprintf("Unknown(%q)", v.Type)
	}
}

func valuesEqualStrict(a, b resp.Value) bool {
	if a.Type != b.Type || a.IsNull != b.IsNull {
		return false
	}
	switch a.Type {
	case resp.SimpleString, resp.Error, resp.BulkString:
		return a.IsNull || bytes.Equal(a.Bulk, b.Bulk)
	case resp.Integer:
		return a.Int == b.Int
	case resp.Array:
		if a.IsNull {
			return true
		}
		if len(a.Array) != len(b.Array) {
			return false
		}
		for i := range a.Array {
			if !valuesEqualStrict(a.Array[i], b.Array[i]) {
				return false
			}
		}
		return true
	default:
		return false
	}
}

// TestDiffAgainstRealRedis sends identical command sequences to real Redis and mini-redis
// and compares every reply. Run with:
//
//	REAL_REDIS_ADDR=127.0.0.1:6379 go test -v -run TestDiffAgainstRealRedis ./internal/server
func TestDiffAgainstRealRedis(t *testing.T) {
	realAddr := os.Getenv("REAL_REDIS_ADDR")
	if realAddr == "" {
		t.Skip("set REAL_REDIS_ADDR=127.0.0.1:6379 to run differential tests against real Redis")
	}

	// Start mini-redis in-process on an ephemeral port.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen mini-redis failed: %v", err)
	}
	st := store.NewShardedStore()
	router := command.NewRouter(st)
	srv := server.NewServer(ln.Addr().String(), router.Execute)
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = srv.Serve(ln)
	}()
	defer func() {
		_ = ln.Close()
		<-done
	}()

	realCli := newDiffClient(t, "real-redis", realAddr)
	defer realCli.close()
	miniCli := newDiffClient(t, "mini-redis", ln.Addr().String())
	defer miniCli.close()

	// Use an isolated prefix so we never collide with other keys in real Redis.
	p := fmt.Sprintf("diff_%d_", time.Now().UnixNano())
	k1, k2, k3, kEmpty, kBin, kUTF8 := p+"k1", p+"k2", p+"k3", p+"empty", p+"bin", p+"utf8"
	kTTL1, kTTL2, kExp := p+"ttl1", p+"ttl2", p+"exp"
	defer func() {
		// Best-effort cleanup on real Redis.
		_ = realCli.do(t, []string{"DEL", k1, k2, k3, kEmpty, kBin, kUTF8, kTTL1, kTTL2, kExp})
	}()

	cases := []struct {
		name string
		args []string
	}{
		{"ping_no_arg", []string{"PING"}},
		{"ping_lower", []string{"ping"}},
		{"ping_one_arg", []string{"PING", "hello"}},
		{"ping_empty_arg", []string{"PING", ""}},
		{"ping_too_many_args", []string{"PING", "a", "b"}},

		{"echo_normal", []string{"ECHO", "hello world"}},
		{"echo_empty", []string{"ECHO", ""}},
		{"echo_binary", []string{"ECHO", "a\r\nb\x00c"}},
		{"echo_no_arg", []string{"ECHO"}},
		{"echo_too_many_args", []string{"ECHO", "a", "b"}},

		{"get_missing", []string{"GET", k1}},
		{"get_no_arg", []string{"GET"}},
		{"get_too_many_args", []string{"GET", k1, k2}},

		{"set_basic", []string{"SET", k1, "val1"}},
		{"get_basic", []string{"GET", k1}},
		{"set_overwrite", []string{"set", k1, "val2"}},
		{"get_after_overwrite", []string{"get", k1}},
		{"set_empty_value", []string{"SET", kEmpty, ""}},
		{"get_empty_value", []string{"GET", kEmpty}},
		{"set_binary_value", []string{"SET", kBin, "line1\r\nline2\x00end"}},
		{"get_binary_value", []string{"GET", kBin}},
		{"set_utf8_value", []string{"SET", kUTF8, "你好 mini-redis"}},
		{"get_utf8_value", []string{"GET", kUTF8}},
		{"set_missing_value", []string{"SET", k1}},
		{"set_extra_invalid_arg", []string{"SET", k1, "v", "BOGUS"}},

		{"exists_single_hit", []string{"EXISTS", k1}},
		{"exists_single_miss", []string{"EXISTS", k3}},
		{"exists_multi_and_duplicate", []string{"EXISTS", k1, k1, kEmpty, k3}},
		{"exists_no_arg", []string{"EXISTS"}},

		{"del_no_arg", []string{"DEL"}},
		{"del_multi_and_duplicate", []string{"DEL", k1, k1, k3, kEmpty}},
		{"del_already_deleted", []string{"DEL", k1}},
		{"get_after_del", []string{"GET", k1}},
		{"exists_after_del", []string{"EXISTS", k1, kEmpty, kBin}},

		{"unknown_cmd_no_args", []string{"NO_SUCH_CMD"}},
		{"unknown_cmd_with_args", []string{"NO_SUCH_CMD", "arg1", "arg2"}},

		// TTL / EXPIRE / PEXPIRE / PTTL / PERSIST differential checks.
		{"ttl_missing", []string{"TTL", kTTL1}},
		{"pttl_missing", []string{"PTTL", kTTL1}},
		{"expire_missing", []string{"EXPIRE", kTTL1, "10"}},
		{"pexpire_missing", []string{"PEXPIRE", kTTL1, "1000"}},
		{"persist_missing", []string{"PERSIST", kTTL1}},

		{"set_ex_zero_err", []string{"SET", kTTL1, "v", "EX", "0"}},
		{"set_ex_neg_err", []string{"SET", kTTL1, "v", "EX", "-5"}},
		{"set_px_zero_err", []string{"SET", kTTL1, "v", "PX", "0"}},
		{"set_px_neg_err", []string{"SET", kTTL1, "v", "PX", "-10"}},
		{"set_ex_not_int_err", []string{"SET", kTTL1, "v", "EX", "abc"}},
		{"set_ex_overflow_err", []string{"SET", kTTL1, "v", "EX", "9223372036854775807"}},
		{"set_ex_missing_val_err", []string{"SET", kTTL1, "v", "EX"}},
		{"set_bad_option_err", []string{"SET", kTTL1, "v", "BOGUS", "10"}},

		{"expire_no_arg_err", []string{"EXPIRE"}},
		{"expire_one_arg_err", []string{"EXPIRE", kTTL1}},
		{"expire_too_many_args_err", []string{"EXPIRE", kTTL1, "10", "20"}},
		{"expire_bad_int_err", []string{"EXPIRE", kTTL1, "abc"}},
		{"pexpire_no_arg_err", []string{"PEXPIRE"}},
		{"pexpire_one_arg_err", []string{"PEXPIRE", kTTL1}},
		{"pexpire_bad_int_err", []string{"PEXPIRE", kTTL1, "abc"}},
		{"ttl_no_arg_err", []string{"TTL"}},
		{"ttl_too_many_args_err", []string{"TTL", kTTL1, kTTL2}},
		{"pttl_no_arg_err", []string{"PTTL"}},
		{"pttl_too_many_args_err", []string{"PTTL", kTTL1, kTTL2}},
		{"persist_no_arg_err", []string{"PERSIST"}},
		{"persist_too_many_args_err", []string{"PERSIST", kTTL1, kTTL2}},

		{"set_permanent_then_ttl", []string{"SET", kTTL1, "v1"}},
		{"ttl_permanent", []string{"TTL", kTTL1}},
		{"pttl_permanent", []string{"PTTL", kTTL1}},
		{"persist_permanent", []string{"PERSIST", kTTL1}},

		{"set_ex_lower_then_persist", []string{"SET", kTTL1, "v2", "ex", "60"}},
		{"persist_with_ttl", []string{"PERSIST", kTTL1}},
		{"ttl_after_persist", []string{"TTL", kTTL1}},
		{"persist_second_time", []string{"PERSIST", kTTL1}},

		{"set_px_lower_then_overwrite", []string{"SET", kTTL1, "v3", "px", "60000"}},
		{"set_overwrite_clears_ttl", []string{"SET", kTTL1, "v4"}},
		{"pttl_after_overwrite", []string{"PTTL", kTTL1}},

		{"expire_zero_deletes", []string{"EXPIRE", kTTL1, "0"}},
		{"get_after_expire_zero", []string{"GET", kTTL1}},
		{"ttl_after_expire_zero", []string{"TTL", kTTL1}},

		{"set_then_expire_neg", []string{"SET", kTTL2, "v"}},
		{"expire_neg_deletes", []string{"EXPIRE", kTTL2, "-5"}},
		{"exists_after_expire_neg", []string{"EXISTS", kTTL2}},

		{"set_then_pexpire_zero", []string{"SET", kTTL2, "v"}},
		{"pexpire_zero_deletes", []string{"PEXPIRE", kTTL2, "0"}},
		{"get_after_pexpire_zero", []string{"GET", kTTL2}},

		{"set_then_pexpire_neg", []string{"SET", kTTL2, "v"}},
		{"pexpire_neg_deletes", []string{"PEXPIRE", kTTL2, "-10"}},
		{"pttl_after_pexpire_neg", []string{"PTTL", kTTL2}},
	}

	var diffs int
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			want := realCli.do(t, tc.args)
			got := miniCli.do(t, tc.args)
			if !valuesEqualStrict(want, got) {
				diffs++
				t.Errorf("DIFF on %q:\n  real-redis: %s\n  mini-redis: %s", tc.args, formatRespValue(want), formatRespValue(got))
			}
		})
	}

	t.Run("pipeline_5_commands_in_order", func(t *testing.T) {
		batch := [][]string{
			{"SET", k2, "p1"},
			{"GET", k2},
			{"EXISTS", k2, k3},
			{"DEL", k2},
			{"GET", k2},
		}
		wants := realCli.doPipeline(t, batch)
		gots := miniCli.doPipeline(t, batch)
		for i := range batch {
			if !valuesEqualStrict(wants[i], gots[i]) {
				diffs++
				t.Errorf("PIPELINE DIFF #%d (%q):\n  real-redis: %s\n  mini-redis: %s",
					i+1, batch[i], formatRespValue(wants[i]), formatRespValue(gots[i]))
			}
		}
	})

	t.Run("ttl_real_expiration_after_px", func(t *testing.T) {
		wantSet := realCli.do(t, []string{"SET", kExp, "ephemeral", "PX", "80"})
		gotSet := miniCli.do(t, []string{"SET", kExp, "ephemeral", "PX", "80"})
		if !valuesEqualStrict(wantSet, gotSet) {
			diffs++
			t.Errorf("DIFF on SET PX 80: real=%s mini=%s", formatRespValue(wantSet), formatRespValue(gotSet))
		}

		// Positive TTL range check before expiration.
		wantPTTL := realCli.do(t, []string{"PTTL", kExp})
		gotPTTL := miniCli.do(t, []string{"PTTL", kExp})
		if wantPTTL.Type != resp.Integer || gotPTTL.Type != resp.Integer || gotPTTL.Int <= 0 || gotPTTL.Int > 80 {
			diffs++
			t.Errorf("DIFF on active PTTL: real=%s mini=%s", formatRespValue(wantPTTL), formatRespValue(gotPTTL))
		}

		time.Sleep(150 * time.Millisecond)

		afterCases := [][]string{
			{"GET", kExp},
			{"EXISTS", kExp},
			{"DEL", kExp},
			{"TTL", kExp},
			{"PTTL", kExp},
			{"EXPIRE", kExp, "10"},
			{"PERSIST", kExp},
		}
		for _, args := range afterCases {
			want := realCli.do(t, args)
			got := miniCli.do(t, args)
			if !valuesEqualStrict(want, got) {
				diffs++
				t.Errorf("EXPIRED DIFF on %q:\n  real-redis: %s\n  mini-redis: %s",
					args, formatRespValue(want), formatRespValue(got))
			}
		}
	})

	t.Logf("differential check finished: %d total diffs found", diffs)
}
