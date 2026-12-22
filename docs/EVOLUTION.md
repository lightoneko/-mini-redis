1. v0 基线热点证据：pprof mutex（25.05%，Store.Set 占 24.87% + isClosed 全局锁）与 alloc_objects（6.85 次/命令）。
2. v1-step1 消锁与复用：atomic.Bool + SetReadDeadline 门控 + 64 分片 ShardedStore + 包级只读回复切片。

数据变化 v0 -> v1
| 场景 (`-c 50 -r 10000 -d 64`) | 命令 | `v0` | `v1-step1` | 相对 `v0` 变化 | 相对真 Redis 7 |
| --- | --- | ---: | ---: | ---: | ---: |
| Pipeline `-P 16` (100w) | `SET` | 107.1w / P50 `0.511ms` / P99 `2.73ms` | 168.4w / P50 `0.215ms` / P99 `2.64ms` | QPS +57.2%，P50 -57.9% | 达到真 Redis 7 的 94.9% |
| Pipeline `-P 16` (100w) | `GET` | 162.9w / P50 `0.207ms` / P99 `4.14ms` | 196.9w / P50 `0.167ms` / P99 `3.53ms` | QPS +20.9%，P50 -19.3% | 达到真 Redis 7 的 88.8% |
| 逐条 (10w) | `SET` | 15.2w / P50 `0.127ms` | 16.9w / P50 `0.111ms` | QPS +11.1% | P50 追平真 Redis (`0.111ms`) |
| 逐条 (10w) | `GET` | 15.5w / P50 `0.119ms` | 17.3w / P50 `0.111ms` | QPS +11.6% | P50 追平真 Redis (`0.111ms`) |

3. v1-step2 降分配与逃逸排查：argsBuf[:0] 复用（+ clear + 高水位缩容）、ReadSlice、以及 WriteValue 栈数组 [32]byte + -gcflags="-m" 抓出 Write(b) 接口穿透逃逸与函数级传染 → 改 WriteByte 做到 0 allocs/op。

修改了一些分配临时对象的函数 变成0 allocs的操作

| 指标 (`-c 50 -r 10000 -d 64`) | `v0` 基线 | `v1` 优化后 | 实测变化 | 对比真 Redis 7 |
| --- | ---: | ---: | ---: | ---: |
| Pipeline `-P 16` `SET` | 107.1w / P50 `0.511ms` / P99 `2.73ms` | 172.1w / P50 `0.207ms` / P99 `2.74ms` | QPS +60.8%，P50 -59.5% | 达真 Redis 7 的 97.1% |
| Pipeline `-P 16` `GET` | 162.9w / P50 `0.207ms` / P99 `4.14ms` | 193.4w / P50 `0.175ms` / P99 `3.18ms` | QPS +18.8%，P99 -23.4% | 达真 Redis 7 的 87.2% |
| 逐条 `SET` / `GET` | 15.2w / 15.5w（P50 `0.127/0.119ms`） | 16.3w / 17.0w（P50 `0.111ms`） | QPS +7.5%～+9.3% | P50 追平真 Redis 7 |
| 用户态锁争抢占比（`mutex`） | 25.05%（`Store.Set` 占 24.87%） | 1.26% | 业务锁争抢几乎清零 | — |
| 单命令堆分配（`alloc_objects`） | 6.85 次/命令 | 4.66 次/命令 | -32%（`extractArgs`/`ReadBytes`/`WriteValue` 全归零） | — |
| `WriteValue` 微基准 | 32~33 B/op, 1~2 allocs/op | 0 B/op, 0 allocs/op | 100% 零堆分配 | — |

4. 剩余 4.66 allocs/cmd 权衡：在 readNbytes、getArrayRESP、cloneByte、SET key 转 string，v1 权衡复杂度与内存安全暂不动。