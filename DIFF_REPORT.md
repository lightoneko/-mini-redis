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
go vet ./...
go test -race -v ./...
?       mini-redis/cmd/server   [no test files]
=== RUN   TestRouterCommandsAndArity
--- PASS: TestRouterCommandsAndArity (0.00s)
=== RUN   TestRouterConcurrentExecute
--- PASS: TestRouterConcurrentExecute (0.01s)
PASS
ok      mini-redis/internal/command     1.024s
=== RUN   TestReadValueValid
=== RUN   TestReadValueValid/simple_string_pong
=== RUN   TestReadValueValid/simple_string_empty
=== RUN   TestReadValueValid/error_message
=== RUN   TestReadValueValid/integer_zero
=== RUN   TestReadValueValid/integer_negative
=== RUN   TestReadValueValid/integer_max_int64
=== RUN   TestReadValueValid/bulk_string_normal
=== RUN   TestReadValueValid/bulk_string_empty_not_null
=== RUN   TestReadValueValid/bulk_string_null
=== RUN   TestReadValueValid/bulk_string_binary_safe_with_crlf_and_nul
=== RUN   TestReadValueValid/array_empty_not_null
=== RUN   TestReadValueValid/array_null
=== RUN   TestReadValueValid/array_get_command
=== RUN   TestReadValueValid/array_nested_mixed
--- PASS: TestReadValueValid (0.00s)
    --- PASS: TestReadValueValid/simple_string_pong (0.00s)
    --- PASS: TestReadValueValid/simple_string_empty (0.00s)
    --- PASS: TestReadValueValid/error_message (0.00s)
    --- PASS: TestReadValueValid/integer_zero (0.00s)
    --- PASS: TestReadValueValid/integer_negative (0.00s)
    --- PASS: TestReadValueValid/integer_max_int64 (0.00s)
    --- PASS: TestReadValueValid/bulk_string_normal (0.00s)
    --- PASS: TestReadValueValid/bulk_string_empty_not_null (0.00s)
    --- PASS: TestReadValueValid/bulk_string_null (0.00s)
    --- PASS: TestReadValueValid/bulk_string_binary_safe_with_crlf_and_nul (0.00s)
    --- PASS: TestReadValueValid/array_empty_not_null (0.00s)
    --- PASS: TestReadValueValid/array_null (0.00s)
    --- PASS: TestReadValueValid/array_get_command (0.00s)
    --- PASS: TestReadValueValid/array_nested_mixed (0.00s)
=== RUN   TestReadValueErrorsAndTruncation
=== RUN   TestReadValueErrorsAndTruncation/clean_eof_on_empty_stream
=== RUN   TestReadValueErrorsAndTruncation/truncated/simple_string_no_crlf
=== RUN   TestReadValueErrorsAndTruncation/truncated/simple_string_only_cr
=== RUN   TestReadValueErrorsAndTruncation/truncated/error_no_crlf
=== RUN   TestReadValueErrorsAndTruncation/truncated/integer_no_crlf
=== RUN   TestReadValueErrorsAndTruncation/truncated/bulk_header_only
=== RUN   TestReadValueErrorsAndTruncation/truncated/bulk_partial_payload
=== RUN   TestReadValueErrorsAndTruncation/truncated/bulk_missing_final_lf
=== RUN   TestReadValueErrorsAndTruncation/truncated/array_missing_second_element
=== RUN   TestReadValueErrorsAndTruncation/invalid/unknown_prefix
=== RUN   TestReadValueErrorsAndTruncation/invalid/simple_string_missing_cr
=== RUN   TestReadValueErrorsAndTruncation/invalid/simple_string_letter_r_trap
=== RUN   TestReadValueErrorsAndTruncation/invalid/simple_string_embedded_cr
=== RUN   TestReadValueErrorsAndTruncation/invalid/error_missing_cr
=== RUN   TestReadValueErrorsAndTruncation/invalid/error_embedded_cr
=== RUN   TestReadValueErrorsAndTruncation/invalid/integer_missing_cr
=== RUN   TestReadValueErrorsAndTruncation/invalid/integer_non_numeric
=== RUN   TestReadValueErrorsAndTruncation/invalid/integer_empty
=== RUN   TestReadValueErrorsAndTruncation/invalid/bulk_negative_len
=== RUN   TestReadValueErrorsAndTruncation/invalid/bulk_large_negative_len
=== RUN   TestReadValueErrorsAndTruncation/invalid/bulk_non_numeric_len
=== RUN   TestReadValueErrorsAndTruncation/invalid/bulk_too_large_oom_guard
=== RUN   TestReadValueErrorsAndTruncation/invalid/bulk_max_int64_overflow_guard
=== RUN   TestReadValueErrorsAndTruncation/invalid/bulk_bad_crlf_suffix
=== RUN   TestReadValueErrorsAndTruncation/invalid/bulk_bad_lf_suffix
=== RUN   TestReadValueErrorsAndTruncation/invalid/bulk_bad_cr_suffix
=== RUN   TestReadValueErrorsAndTruncation/invalid/array_negative_len
=== RUN   TestReadValueErrorsAndTruncation/invalid/array_large_negative_len
=== RUN   TestReadValueErrorsAndTruncation/invalid/array_non_numeric_len
=== RUN   TestReadValueErrorsAndTruncation/invalid/array_too_large_oom_guard
--- PASS: TestReadValueErrorsAndTruncation (0.00s)
    --- PASS: TestReadValueErrorsAndTruncation/clean_eof_on_empty_stream (0.00s)
    --- PASS: TestReadValueErrorsAndTruncation/truncated/simple_string_no_crlf (0.00s)
    --- PASS: TestReadValueErrorsAndTruncation/truncated/simple_string_only_cr (0.00s)
    --- PASS: TestReadValueErrorsAndTruncation/truncated/error_no_crlf (0.00s)
    --- PASS: TestReadValueErrorsAndTruncation/truncated/integer_no_crlf (0.00s)
    --- PASS: TestReadValueErrorsAndTruncation/truncated/bulk_header_only (0.00s)
    --- PASS: TestReadValueErrorsAndTruncation/truncated/bulk_partial_payload (0.00s)
    --- PASS: TestReadValueErrorsAndTruncation/truncated/bulk_missing_final_lf (0.00s)
    --- PASS: TestReadValueErrorsAndTruncation/truncated/array_missing_second_element (0.00s)
    --- PASS: TestReadValueErrorsAndTruncation/invalid/unknown_prefix (0.00s)
    --- PASS: TestReadValueErrorsAndTruncation/invalid/simple_string_missing_cr (0.00s)
    --- PASS: TestReadValueErrorsAndTruncation/invalid/simple_string_letter_r_trap (0.00s)
    --- PASS: TestReadValueErrorsAndTruncation/invalid/simple_string_embedded_cr (0.00s)
    --- PASS: TestReadValueErrorsAndTruncation/invalid/error_missing_cr (0.00s)
    --- PASS: TestReadValueErrorsAndTruncation/invalid/error_embedded_cr (0.00s)
    --- PASS: TestReadValueErrorsAndTruncation/invalid/integer_missing_cr (0.00s)
    --- PASS: TestReadValueErrorsAndTruncation/invalid/integer_non_numeric (0.00s)
    --- PASS: TestReadValueErrorsAndTruncation/invalid/integer_empty (0.00s)
    --- PASS: TestReadValueErrorsAndTruncation/invalid/bulk_negative_len (0.00s)
    --- PASS: TestReadValueErrorsAndTruncation/invalid/bulk_large_negative_len (0.00s)
    --- PASS: TestReadValueErrorsAndTruncation/invalid/bulk_non_numeric_len (0.00s)
    --- PASS: TestReadValueErrorsAndTruncation/invalid/bulk_too_large_oom_guard (0.00s)
    --- PASS: TestReadValueErrorsAndTruncation/invalid/bulk_max_int64_overflow_guard (0.00s)
    --- PASS: TestReadValueErrorsAndTruncation/invalid/bulk_bad_crlf_suffix (0.00s)
    --- PASS: TestReadValueErrorsAndTruncation/invalid/bulk_bad_lf_suffix (0.00s)
    --- PASS: TestReadValueErrorsAndTruncation/invalid/bulk_bad_cr_suffix (0.00s)
    --- PASS: TestReadValueErrorsAndTruncation/invalid/array_negative_len (0.00s)
    --- PASS: TestReadValueErrorsAndTruncation/invalid/array_large_negative_len (0.00s)
    --- PASS: TestReadValueErrorsAndTruncation/invalid/array_non_numeric_len (0.00s)
    --- PASS: TestReadValueErrorsAndTruncation/invalid/array_too_large_oom_guard (0.00s)
=== RUN   TestReadValueStickyAndFragmentedPackets
--- PASS: TestReadValueStickyAndFragmentedPackets (0.00s)
=== RUN   TestWriteValueValid
=== RUN   TestWriteValueValid/simple_string_pong
=== RUN   TestWriteValueValid/simple_string_empty
=== RUN   TestWriteValueValid/error_message
=== RUN   TestWriteValueValid/integer_zero
=== RUN   TestWriteValueValid/integer_negative
=== RUN   TestWriteValueValid/bulk_string_normal
=== RUN   TestWriteValueValid/bulk_string_empty_not_null
=== RUN   TestWriteValueValid/bulk_string_null
=== RUN   TestWriteValueValid/bulk_string_binary_safe
=== RUN   TestWriteValueValid/array_empty_not_null
=== RUN   TestWriteValueValid/array_null
=== RUN   TestWriteValueValid/array_nested_mixed
--- PASS: TestWriteValueValid (0.00s)
    --- PASS: TestWriteValueValid/simple_string_pong (0.00s)
    --- PASS: TestWriteValueValid/simple_string_empty (0.00s)
    --- PASS: TestWriteValueValid/error_message (0.00s)
    --- PASS: TestWriteValueValid/integer_zero (0.00s)
    --- PASS: TestWriteValueValid/integer_negative (0.00s)
    --- PASS: TestWriteValueValid/bulk_string_normal (0.00s)
    --- PASS: TestWriteValueValid/bulk_string_empty_not_null (0.00s)
    --- PASS: TestWriteValueValid/bulk_string_null (0.00s)
    --- PASS: TestWriteValueValid/bulk_string_binary_safe (0.00s)
    --- PASS: TestWriteValueValid/array_empty_not_null (0.00s)
    --- PASS: TestWriteValueValid/array_null (0.00s)
    --- PASS: TestWriteValueValid/array_nested_mixed (0.00s)
=== RUN   TestWriteValueErrors
=== RUN   TestWriteValueErrors/unknown_type
=== RUN   TestWriteValueErrors/simple_string_with_cr
=== RUN   TestWriteValueErrors/simple_string_with_lf
=== RUN   TestWriteValueErrors/error_with_cr
=== RUN   TestWriteValueErrors/error_with_lf
=== RUN   TestWriteValueErrors/array_with_invalid_child
=== RUN   TestWriteValueErrors/array_propagates_writer_error
--- PASS: TestWriteValueErrors (0.00s)
    --- PASS: TestWriteValueErrors/unknown_type (0.00s)
    --- PASS: TestWriteValueErrors/simple_string_with_cr (0.00s)
    --- PASS: TestWriteValueErrors/simple_string_with_lf (0.00s)
    --- PASS: TestWriteValueErrors/error_with_cr (0.00s)
    --- PASS: TestWriteValueErrors/error_with_lf (0.00s)
    --- PASS: TestWriteValueErrors/array_with_invalid_child (0.00s)
    --- PASS: TestWriteValueErrors/array_propagates_writer_error (0.00s)
=== RUN   TestRoundTrip
--- PASS: TestRoundTrip (0.00s)
PASS
ok      mini-redis/internal/resp        (cached)
=== RUN   TestServerMultiCommandsOnSingleConn
--- PASS: TestServerMultiCommandsOnSingleConn (0.02s)
=== RUN   TestServerBadFramesDoNotCallHandlerOrCrash
=== RUN   TestServerBadFramesDoNotCallHandlerOrCrash/empty_array
2026/12/17 14:07:27 Error RESP value line : Size of Array is 0
=== RUN   TestServerBadFramesDoNotCallHandlerOrCrash/null_array
2026/12/17 14:07:27 Error RESP value line : Array is Null
=== RUN   TestServerBadFramesDoNotCallHandlerOrCrash/bare_bulk_string
2026/12/17 14:07:27 Error RESP value line : The Value is not Array
=== RUN   TestServerBadFramesDoNotCallHandlerOrCrash/array_with_null_elem
2026/12/17 14:07:27 Error RESP value line : BulkString is Null
=== RUN   TestServerBadFramesDoNotCallHandlerOrCrash/nested_array
2026/12/17 14:07:27 Error RESP value line : The element is not BulkString
=== RUN   TestServerBadFramesDoNotCallHandlerOrCrash/invalid_syntax
2026/12/17 14:07:27 Error read RESP Value : invalid resp type
--- PASS: TestServerBadFramesDoNotCallHandlerOrCrash (0.00s)
    --- PASS: TestServerBadFramesDoNotCallHandlerOrCrash/empty_array (0.00s)
    --- PASS: TestServerBadFramesDoNotCallHandlerOrCrash/null_array (0.00s)
    --- PASS: TestServerBadFramesDoNotCallHandlerOrCrash/bare_bulk_string (0.00s)
    --- PASS: TestServerBadFramesDoNotCallHandlerOrCrash/array_with_null_elem (0.00s)
    --- PASS: TestServerBadFramesDoNotCallHandlerOrCrash/nested_array (0.00s)
    --- PASS: TestServerBadFramesDoNotCallHandlerOrCrash/invalid_syntax (0.00s)
=== RUN   TestServerConcurrentClients
--- PASS: TestServerConcurrentClients (0.01s)
=== RUN   TestDiffAgainstRealRedis
    diff_test.go:146: set REAL_REDIS_ADDR=127.0.0.1:6379 to run differential tests against real Redis
--- SKIP: TestDiffAgainstRealRedis (0.00s)
PASS
ok      mini-redis/internal/server      1.052s
=== RUN   TestStoreCRUDAndMultiKeys
--- PASS: TestStoreCRUDAndMultiKeys (0.00s)
=== RUN   TestStoreByteSliceIsolation
--- PASS: TestStoreByteSliceIsolation (0.00s)
=== RUN   TestStoreConcurrentAccess
--- PASS: TestStoreConcurrentAccess (0.02s)
PASS
ok      mini-redis/internal/store       (cached)
hina@StarLight:/mnt/d/ObsiRepository/AFTERaLgo/mini-redis$

我看了下 real redis似乎是小写的方法名 而且没有<>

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