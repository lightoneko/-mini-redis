在real-redis里面 对Resp值的返回是有要求的， 比如返回错误时 格式是ERR wrong number of arguments for '小写命令名' command
同时SET方法还有可选参数 需要处理

测试方法

cd /mnt/d/ObsiRepository/AFTERaLgo/mini-redis
REAL_REDIS_ADDR=127.0.0.1:6379 go test -race -v -run TestDiffAgainstRealRedis ./internal/server
make check

BEFORE

hina@StarLight:~$ cd /mnt/d/ObsiRepository/AFTERaLgo/mini-redis
REAL_REDIS_ADDR=127.0.0.1:6379 go test -race -v -run TestDiffAgainstRealRedis ./internal/server
make check
=== RUN   TestDiffAgainstRealRedis
=== RUN   TestDiffAgainstRealRedis/ping_no_arg
=== RUN   TestDiffAgainstRealRedis/ping_lower
=== RUN   TestDiffAgainstRealRedis/ping_one_arg
=== RUN   TestDiffAgainstRealRedis/ping_empty_arg
=== RUN   TestDiffAgainstRealRedis/ping_too_many_args
    diff_test.go:235: DIFF on ["PING" "a" "b"]:
          real-redis: Error("ERR wrong number of arguments for 'ping' command")
          mini-redis: Error("ERR wrong number of arguments for '<PING>' command")
=== RUN   TestDiffAgainstRealRedis/echo_normal
=== RUN   TestDiffAgainstRealRedis/echo_empty
=== RUN   TestDiffAgainstRealRedis/echo_binary
=== RUN   TestDiffAgainstRealRedis/echo_no_arg
    diff_test.go:235: DIFF on ["ECHO"]:
          real-redis: Error("ERR wrong number of arguments for 'echo' command")
          mini-redis: Error("ERR wrong number of arguments for '<ECHO>' command")
=== RUN   TestDiffAgainstRealRedis/echo_too_many_args
    diff_test.go:235: DIFF on ["ECHO" "a" "b"]:
          real-redis: Error("ERR wrong number of arguments for 'echo' command")
          mini-redis: Error("ERR wrong number of arguments for '<ECHO>' command")
=== RUN   TestDiffAgainstRealRedis/get_missing
=== RUN   TestDiffAgainstRealRedis/get_no_arg
    diff_test.go:235: DIFF on ["GET"]:
          real-redis: Error("ERR wrong number of arguments for 'get' command")
          mini-redis: Error("ERR wrong number of arguments for '<GET>' command")
=== RUN   TestDiffAgainstRealRedis/get_too_many_args
    diff_test.go:235: DIFF on ["GET" "diff_1797487644791950989_k1" "diff_1797487644791950989_k2"]:
          real-redis: Error("ERR wrong number of arguments for 'get' command")
          mini-redis: Error("ERR wrong number of arguments for '<GET>' command")
=== RUN   TestDiffAgainstRealRedis/set_basic
=== RUN   TestDiffAgainstRealRedis/get_basic
=== RUN   TestDiffAgainstRealRedis/set_overwrite
=== RUN   TestDiffAgainstRealRedis/get_after_overwrite
=== RUN   TestDiffAgainstRealRedis/set_empty_value
=== RUN   TestDiffAgainstRealRedis/get_empty_value
=== RUN   TestDiffAgainstRealRedis/set_binary_value
=== RUN   TestDiffAgainstRealRedis/get_binary_value
=== RUN   TestDiffAgainstRealRedis/set_utf8_value
=== RUN   TestDiffAgainstRealRedis/get_utf8_value
=== RUN   TestDiffAgainstRealRedis/set_missing_value
    diff_test.go:235: DIFF on ["SET" "diff_1797487644791950989_k1"]:
          real-redis: Error("ERR wrong number of arguments for 'set' command")
          mini-redis: Error("ERR wrong number of arguments for '<SET>' command")
=== RUN   TestDiffAgainstRealRedis/set_extra_invalid_arg
=== RUN   TestDiffAgainstRealRedis/exists_single_hit
=== RUN   TestDiffAgainstRealRedis/exists_single_miss
=== RUN   TestDiffAgainstRealRedis/exists_multi_and_duplicate
=== RUN   TestDiffAgainstRealRedis/exists_no_arg
    diff_test.go:235: DIFF on ["EXISTS"]:
          real-redis: Error("ERR wrong number of arguments for 'exists' command")
          mini-redis: Error("ERR wrong number of arguments for '<EXISTS>' command")
=== RUN   TestDiffAgainstRealRedis/del_no_arg
    diff_test.go:235: DIFF on ["DEL"]:
          real-redis: Error("ERR wrong number of arguments for 'del' command")
          mini-redis: Error("ERR wrong number of arguments for '<DEL>' command")
=== RUN   TestDiffAgainstRealRedis/del_multi_and_duplicate
=== RUN   TestDiffAgainstRealRedis/del_already_deleted
=== RUN   TestDiffAgainstRealRedis/get_after_del
=== RUN   TestDiffAgainstRealRedis/exists_after_del
=== RUN   TestDiffAgainstRealRedis/unknown_cmd_no_args
    diff_test.go:235: DIFF on ["NO_SUCH_CMD"]:
          real-redis: Error("ERR unknown command 'NO_SUCH_CMD', with args beginning with: ")
          mini-redis: Error("ERR unknown command 'NO_SUCH_CMD', with args beginning with:")
=== RUN   TestDiffAgainstRealRedis/unknown_cmd_with_args
    diff_test.go:235: DIFF on ["NO_SUCH_CMD" "arg1" "arg2"]:
          real-redis: Error("ERR unknown command 'NO_SUCH_CMD', with args beginning with: 'arg1' 'arg2' ")
          mini-redis: Error("ERR unknown command 'NO_SUCH_CMD', with args beginning with:'arg1''arg2'")
=== RUN   TestDiffAgainstRealRedis/pipeline_5_commands_in_order
=== NAME  TestDiffAgainstRealRedis
    diff_test.go:259: differential check finished: 10 total diffs found
--- FAIL: TestDiffAgainstRealRedis (0.04s)
    --- PASS: TestDiffAgainstRealRedis/ping_no_arg (0.00s)
    --- PASS: TestDiffAgainstRealRedis/ping_lower (0.00s)
    --- PASS: TestDiffAgainstRealRedis/ping_one_arg (0.00s)
    --- PASS: TestDiffAgainstRealRedis/ping_empty_arg (0.00s)
    --- FAIL: TestDiffAgainstRealRedis/ping_too_many_args (0.00s)
    --- PASS: TestDiffAgainstRealRedis/echo_normal (0.00s)
    --- PASS: TestDiffAgainstRealRedis/echo_empty (0.00s)
    --- PASS: TestDiffAgainstRealRedis/echo_binary (0.00s)
    --- FAIL: TestDiffAgainstRealRedis/echo_no_arg (0.00s)
    --- FAIL: TestDiffAgainstRealRedis/echo_too_many_args (0.00s)
    --- PASS: TestDiffAgainstRealRedis/get_missing (0.00s)
    --- FAIL: TestDiffAgainstRealRedis/get_no_arg (0.00s)
    --- FAIL: TestDiffAgainstRealRedis/get_too_many_args (0.00s)
    --- PASS: TestDiffAgainstRealRedis/set_basic (0.00s)
    --- PASS: TestDiffAgainstRealRedis/get_basic (0.00s)
    --- PASS: TestDiffAgainstRealRedis/set_overwrite (0.00s)
    --- PASS: TestDiffAgainstRealRedis/get_after_overwrite (0.00s)
    --- PASS: TestDiffAgainstRealRedis/set_empty_value (0.00s)
    --- PASS: TestDiffAgainstRealRedis/get_empty_value (0.00s)
    --- PASS: TestDiffAgainstRealRedis/set_binary_value (0.00s)
    --- PASS: TestDiffAgainstRealRedis/get_binary_value (0.00s)
    --- PASS: TestDiffAgainstRealRedis/set_utf8_value (0.00s)
    --- PASS: TestDiffAgainstRealRedis/get_utf8_value (0.00s)
    --- FAIL: TestDiffAgainstRealRedis/set_missing_value (0.00s)
    --- PASS: TestDiffAgainstRealRedis/set_extra_invalid_arg (0.00s)
    --- PASS: TestDiffAgainstRealRedis/exists_single_hit (0.00s)
    --- PASS: TestDiffAgainstRealRedis/exists_single_miss (0.00s)
    --- PASS: TestDiffAgainstRealRedis/exists_multi_and_duplicate (0.00s)
    --- FAIL: TestDiffAgainstRealRedis/exists_no_arg (0.00s)
    --- FAIL: TestDiffAgainstRealRedis/del_no_arg (0.00s)
    --- PASS: TestDiffAgainstRealRedis/del_multi_and_duplicate (0.00s)
    --- PASS: TestDiffAgainstRealRedis/del_already_deleted (0.00s)
    --- PASS: TestDiffAgainstRealRedis/get_after_del (0.00s)
    --- PASS: TestDiffAgainstRealRedis/exists_after_del (0.00s)
    --- FAIL: TestDiffAgainstRealRedis/unknown_cmd_no_args (0.00s)
    --- FAIL: TestDiffAgainstRealRedis/unknown_cmd_with_args (0.00s)
    --- PASS: TestDiffAgainstRealRedis/pipeline_5_commands_in_order (0.00s)
FAIL
FAIL    mini-redis/internal/server      0.053s
FAIL

AFTER

hina@StarLight:/mnt/d/ObsiRepository/AFTERaLgo/mini-redis$ REAL_REDIS_ADDR=127.0.0.1:6379 go test -race -v -run TestDiffAgainstRealRedis ./internal/server
=== RUN   TestDiffAgainstRealRedis
=== RUN   TestDiffAgainstRealRedis/ping_no_arg
=== RUN   TestDiffAgainstRealRedis/ping_lower
=== RUN   TestDiffAgainstRealRedis/ping_one_arg
=== RUN   TestDiffAgainstRealRedis/ping_empty_arg
=== RUN   TestDiffAgainstRealRedis/ping_too_many_args
=== RUN   TestDiffAgainstRealRedis/echo_normal
=== RUN   TestDiffAgainstRealRedis/echo_empty
=== RUN   TestDiffAgainstRealRedis/echo_binary
=== RUN   TestDiffAgainstRealRedis/echo_no_arg
=== RUN   TestDiffAgainstRealRedis/echo_too_many_args
=== RUN   TestDiffAgainstRealRedis/get_missing
=== RUN   TestDiffAgainstRealRedis/get_no_arg
=== RUN   TestDiffAgainstRealRedis/get_too_many_args
=== RUN   TestDiffAgainstRealRedis/set_basic
=== RUN   TestDiffAgainstRealRedis/get_basic
=== RUN   TestDiffAgainstRealRedis/set_overwrite
=== RUN   TestDiffAgainstRealRedis/get_after_overwrite
=== RUN   TestDiffAgainstRealRedis/set_empty_value
=== RUN   TestDiffAgainstRealRedis/get_empty_value
=== RUN   TestDiffAgainstRealRedis/set_binary_value
=== RUN   TestDiffAgainstRealRedis/get_binary_value
=== RUN   TestDiffAgainstRealRedis/set_utf8_value
=== RUN   TestDiffAgainstRealRedis/get_utf8_value
=== RUN   TestDiffAgainstRealRedis/set_missing_value
=== RUN   TestDiffAgainstRealRedis/set_extra_invalid_arg
=== RUN   TestDiffAgainstRealRedis/exists_single_hit
=== RUN   TestDiffAgainstRealRedis/exists_single_miss
=== RUN   TestDiffAgainstRealRedis/exists_multi_and_duplicate
=== RUN   TestDiffAgainstRealRedis/exists_no_arg
=== RUN   TestDiffAgainstRealRedis/del_no_arg
=== RUN   TestDiffAgainstRealRedis/del_multi_and_duplicate
=== RUN   TestDiffAgainstRealRedis/del_already_deleted
=== RUN   TestDiffAgainstRealRedis/get_after_del
=== RUN   TestDiffAgainstRealRedis/exists_after_del
=== RUN   TestDiffAgainstRealRedis/unknown_cmd_no_args
=== RUN   TestDiffAgainstRealRedis/unknown_cmd_with_args
=== RUN   TestDiffAgainstRealRedis/pipeline_5_commands_in_order
=== NAME  TestDiffAgainstRealRedis
    diff_test.go:259: differential check finished: 0 total diffs found
--- PASS: TestDiffAgainstRealRedis (0.04s)
    --- PASS: TestDiffAgainstRealRedis/ping_no_arg (0.00s)
    --- PASS: TestDiffAgainstRealRedis/ping_lower (0.00s)
    --- PASS: TestDiffAgainstRealRedis/ping_one_arg (0.00s)
    --- PASS: TestDiffAgainstRealRedis/ping_empty_arg (0.00s)
    --- PASS: TestDiffAgainstRealRedis/ping_too_many_args (0.00s)
    --- PASS: TestDiffAgainstRealRedis/echo_normal (0.00s)
    --- PASS: TestDiffAgainstRealRedis/echo_empty (0.00s)
    --- PASS: TestDiffAgainstRealRedis/echo_binary (0.00s)
    --- PASS: TestDiffAgainstRealRedis/echo_no_arg (0.00s)
    --- PASS: TestDiffAgainstRealRedis/echo_too_many_args (0.00s)
    --- PASS: TestDiffAgainstRealRedis/get_missing (0.00s)
    --- PASS: TestDiffAgainstRealRedis/get_no_arg (0.00s)
    --- PASS: TestDiffAgainstRealRedis/get_too_many_args (0.00s)
    --- PASS: TestDiffAgainstRealRedis/set_basic (0.00s)
    --- PASS: TestDiffAgainstRealRedis/get_basic (0.00s)
    --- PASS: TestDiffAgainstRealRedis/set_overwrite (0.00s)
    --- PASS: TestDiffAgainstRealRedis/get_after_overwrite (0.00s)
    --- PASS: TestDiffAgainstRealRedis/set_empty_value (0.00s)
    --- PASS: TestDiffAgainstRealRedis/get_empty_value (0.00s)
    --- PASS: TestDiffAgainstRealRedis/set_binary_value (0.00s)
    --- PASS: TestDiffAgainstRealRedis/get_binary_value (0.00s)
    --- PASS: TestDiffAgainstRealRedis/set_utf8_value (0.00s)
    --- PASS: TestDiffAgainstRealRedis/get_utf8_value (0.00s)
    --- PASS: TestDiffAgainstRealRedis/set_missing_value (0.00s)
    --- PASS: TestDiffAgainstRealRedis/set_extra_invalid_arg (0.00s)
    --- PASS: TestDiffAgainstRealRedis/exists_single_hit (0.00s)
    --- PASS: TestDiffAgainstRealRedis/exists_single_miss (0.00s)
    --- PASS: TestDiffAgainstRealRedis/exists_multi_and_duplicate (0.00s)
    --- PASS: TestDiffAgainstRealRedis/exists_no_arg (0.00s)
    --- PASS: TestDiffAgainstRealRedis/del_no_arg (0.00s)
    --- PASS: TestDiffAgainstRealRedis/del_multi_and_duplicate (0.00s)
    --- PASS: TestDiffAgainstRealRedis/del_already_deleted (0.00s)
    --- PASS: TestDiffAgainstRealRedis/get_after_del (0.00s)
    --- PASS: TestDiffAgainstRealRedis/exists_after_del (0.00s)
    --- PASS: TestDiffAgainstRealRedis/unknown_cmd_no_args (0.00s)
    --- PASS: TestDiffAgainstRealRedis/unknown_cmd_with_args (0.00s)
    --- PASS: TestDiffAgainstRealRedis/pipeline_5_commands_in_order (0.00s)
PASS
ok      mini-redis/internal/server      1.070s
hina@StarLight:/mnt/d/ObsiRepository/AFTERaLgo/mini-redis$