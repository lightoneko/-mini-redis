#### 环境消息 
CPU : 13th Gen Intel(R) Core(TM) i9-13900HX (2.20 GHz)
内存 : 15Gi
Go 版本: Go 1.27.4
redis-benchmark : 7.0.15
git rev-parse --short HEAD : 3b65bb
OS 环境（WSL2 Ubuntu）

#### 测试命令
 
##### 记录环境信息
go version
redis-benchmark --version
lscpu | grep -E 'Model name|CPU\(s\):' | head -n 2
free -h

##### 1A. mini-redis (6380) - 常规逐条
redis-benchmark -h 127.0.0.1 -p 6380 -t set,get -n 100000 -c 50 -r 10000 -d 64

##### 3A. 真 Redis 7 容器内原生 loopback - 常规逐条
docker exec todo-redis redis-benchmark -t set,get -n 100000 -c 50 -r 10000 -d 64 --csv

##### 3B. 真 Redis 7 容器内原生 loopback - Pipeline (-P 16, 100万条跑稳)
docker exec todo-redis redis-benchmark -t set,get -n 1000000 -c 50 -P 16 -r 10000 -d 64 --csv

##### 3C. mini-redis 同口径 -P 16 也补跑一次 100万条（端口 6380，先确保 bin/mini-redis 在跑）
redis-benchmark -h 127.0.0.1 -p 6380 -t set,get -n 1000000 -c 50 -P 16 -r 10000 -d 64 --csv

##### 性能对比

| 场景 (`-c 50 -r 10000 -d 64`) | 目标 | 命令 | QPS (req/s) | 相对真 Redis | P50 (ms) | P99 (ms) |
| --- | --- | --- | ---: | ---: | ---: | ---: |
| 逐条 (`-n 100k`) | `mini-redis` (v0, 原生 `lo`) | `SET` | 151,976 | 72.2% | 0.127 | 3.023 |
| 逐条 (`-n 100k`) | 真 Redis 7 (容器内原生 `lo`) | `SET` | 210,526 | 100% | 0.111 | 0.319 |
| 逐条 (`-n 100k`) | `mini-redis` (v0, 原生 `lo`) | `GET` | 155,280 | 67.2% | 0.119 | 3.479 |
| 逐条 (`-n 100k`) | 真 Redis 7 (容器内原生 `lo`) | `GET` | 230,947 | 100% | 0.111 | 0.255 |
| Pipeline `-P 16` (`-n 1M`) | `mini-redis` (v0, 原生 `lo`) | `SET` | 1,070,664 | 60.4% | 0.511 | 2.727 |
| Pipeline `-P 16` (`-n 1M`) | 真 Redis 7 (容器内原生 `lo`) | `SET` | 1,773,050 | 100% | 0.391 | 0.623 |
| Pipeline `-P 16` (`-n 1M`) | `mini-redis` (v0, 原生 `lo`) | `GET` | 1,628,664 | 73.5% | 0.207 | 4.143 |
| Pipeline `-P 16` (`-n 1M`) | 真 Redis 7 (容器内原生 `lo`) | `GET` | 2,217,295 | 100% | 0.303 | 0.559 |

#### 当前性能瓶颈分析

大概和原生Redis的性能差距是30%~40%
主要问题出现在Server全局共享锁（高频调用isServerClosed()函数）Store共享读写锁 从数据可以看出 SET性能低于GET 问题就出现在Store的锁上
还有部分性能问题出现在string()、cloneByte、extractArgs、Readvalue的函数上 高频地分配小对象 触发Go GC抖动，导致P99尾延迟比真Redis高5~13倍

当然还存在实验局限 同机运行client和server抢CPU 纯 String 子集（尚未含 TTL/LRU/AOF 开销）+ WSL2 非物理 Linux 服务器


---

已经改成ShardedMap实现分片锁

修改了一些分配临时对象的函数 变成0 allocs的操作

| 指标 (`-c 50 -r 10000 -d 64`) | `v0` 基线 | `v1` 优化后 | 实测变化 | 对比真 Redis 7 |
| --- | ---: | ---: | ---: | ---: |
| Pipeline `-P 16` `SET` | 107.1w / P50 `0.511ms` / P99 `2.73ms` | 172.1w / P50 `0.207ms` / P99 `2.74ms` | QPS +60.8%，P50 -59.5% | 达真 Redis 7 的 97.1% |
| Pipeline `-P 16` `GET` | 162.9w / P50 `0.207ms` / P99 `4.14ms` | 193.4w / P50 `0.175ms` / P99 `3.18ms` | QPS +18.8%，P99 -23.4% | 达真 Redis 7 的 87.2% |
| 逐条 `SET` / `GET` | 15.2w / 15.5w（P50 `0.127/0.119ms`） | 16.3w / 17.0w（P50 `0.111ms`） | QPS +7.5%～+9.3% | P50 追平真 Redis 7 |
| 用户态锁争抢占比（`mutex`） | 25.05%（`Store.Set` 占 24.87%） | 1.26% | 业务锁争抢几乎清零 | — |
| 单命令堆分配（`alloc_objects`） | 6.85 次/命令 | 4.66 次/命令 | -32%（`extractArgs`/`ReadBytes`/`WriteValue` 全归零） | — |
| `WriteValue` 微基准 | 32~33 B/op, 1~2 allocs/op | 0 B/op, 0 allocs/op | 100% 零堆分配 | — |

