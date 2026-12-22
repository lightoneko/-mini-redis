hina@StarLight:/mnt/d/ObsiRepository/AFTERaLgo/mini-redis$ redis-benchmark -h 127.0.0.1 -p 6380 -t set,get -n 20000000 -c 50 -P 16 -r 10000 -d 64
WARNING: Could not fetch server CONFIG
====== SET ======
  20000000 requests completed in 17.39 seconds
  50 parallel clients
  64 bytes payload
  keep alive: 1
  multi-thread: no

Latency by percentile distribution:
0.000% <= 0.023 milliseconds (cumulative count 752)
50.000% <= 0.447 milliseconds (cumulative count 10059472)
75.000% <= 0.911 milliseconds (cumulative count 15044096)
87.500% <= 1.391 milliseconds (cumulative count 17518064)
93.750% <= 1.823 milliseconds (cumulative count 18754672)
96.875% <= 2.199 milliseconds (cumulative count 19383280)
98.438% <= 2.543 milliseconds (cumulative count 19690688)
99.219% <= 2.887 milliseconds (cumulative count 19845872)
99.609% <= 3.255 milliseconds (cumulative count 19922240)
99.805% <= 3.663 milliseconds (cumulative count 19961328)
99.902% <= 4.111 milliseconds (cumulative count 19980560)
99.951% <= 4.599 milliseconds (cumulative count 19990240)
99.976% <= 5.071 milliseconds (cumulative count 19995136)
99.988% <= 5.679 milliseconds (cumulative count 19997600)
99.994% <= 6.143 milliseconds (cumulative count 19998800)
99.997% <= 7.167 milliseconds (cumulative count 19999392)
99.998% <= 7.559 milliseconds (cumulative count 19999696)
99.999% <= 9.871 milliseconds (cumulative count 19999856)
100.000% <= 10.215 milliseconds (cumulative count 19999936)
100.000% <= 10.623 milliseconds (cumulative count 19999968)
100.000% <= 10.727 milliseconds (cumulative count 19999984)
100.000% <= 10.903 milliseconds (cumulative count 20000000)
100.000% <= 10.903 milliseconds (cumulative count 20000000)

Cumulative distribution of latencies:
9.166% <= 0.103 milliseconds (cumulative count 1833104)
26.527% <= 0.207 milliseconds (cumulative count 5305376)
37.572% <= 0.303 milliseconds (cumulative count 7514448)
47.120% <= 0.407 milliseconds (cumulative count 9424016)
54.374% <= 0.503 milliseconds (cumulative count 10874768)
61.011% <= 0.607 milliseconds (cumulative count 12202176)
66.268% <= 0.703 milliseconds (cumulative count 13253568)
71.144% <= 0.807 milliseconds (cumulative count 14228864)
74.930% <= 0.903 milliseconds (cumulative count 14986096)
78.400% <= 1.007 milliseconds (cumulative count 15680064)
81.191% <= 1.103 milliseconds (cumulative count 16238112)
83.814% <= 1.207 milliseconds (cumulative count 16762768)
85.891% <= 1.303 milliseconds (cumulative count 17178112)
87.870% <= 1.407 milliseconds (cumulative count 17574064)
89.502% <= 1.503 milliseconds (cumulative count 17900352)
91.097% <= 1.607 milliseconds (cumulative count 18219360)
92.397% <= 1.703 milliseconds (cumulative count 18479312)
93.605% <= 1.807 milliseconds (cumulative count 18720960)
94.603% <= 1.903 milliseconds (cumulative count 18920656)
95.549% <= 2.007 milliseconds (cumulative count 19109872)
96.275% <= 2.103 milliseconds (cumulative count 19255072)
99.485% <= 3.103 milliseconds (cumulative count 19897056)
99.902% <= 4.103 milliseconds (cumulative count 19980400)
99.976% <= 5.103 milliseconds (cumulative count 19995248)
99.994% <= 6.103 milliseconds (cumulative count 19998704)
99.997% <= 7.103 milliseconds (cumulative count 19999376)
99.999% <= 8.103 milliseconds (cumulative count 19999792)
99.999% <= 9.103 milliseconds (cumulative count 19999808)
100.000% <= 10.103 milliseconds (cumulative count 19999920)
100.000% <= 11.103 milliseconds (cumulative count 20000000)

Summary:
  throughput summary: 1149821.88 requests per second
  latency summary (msec):
          avg       min       p50       p95       p99       max
        0.655     0.016     0.447     1.951     2.767    10.903
====== GET ======
  20000000 requests completed in 12.22 seconds
  50 parallel clients
  64 bytes payload
  keep alive: 1
  multi-thread: no

Latency by percentile distribution:
0.000% <= 0.015 milliseconds (cumulative count 128)
50.000% <= 0.191 milliseconds (cumulative count 10222912)
75.000% <= 0.415 milliseconds (cumulative count 15084288)
87.500% <= 0.791 milliseconds (cumulative count 17520400)
93.750% <= 1.391 milliseconds (cumulative count 18756112)
96.875% <= 2.263 milliseconds (cumulative count 19375648)
98.438% <= 3.255 milliseconds (cumulative count 19688848)
99.219% <= 4.303 milliseconds (cumulative count 19844272)
99.609% <= 5.327 milliseconds (cumulative count 19922048)
99.805% <= 6.255 milliseconds (cumulative count 19961056)
99.902% <= 7.135 milliseconds (cumulative count 19980672)
99.951% <= 7.983 milliseconds (cumulative count 19990288)
99.976% <= 8.679 milliseconds (cumulative count 19995136)
99.988% <= 9.551 milliseconds (cumulative count 19997568)
99.994% <= 10.551 milliseconds (cumulative count 19998800)
99.997% <= 11.655 milliseconds (cumulative count 19999392)
99.998% <= 11.919 milliseconds (cumulative count 19999696)
99.999% <= 12.343 milliseconds (cumulative count 19999856)
100.000% <= 13.967 milliseconds (cumulative count 19999936)
100.000% <= 14.111 milliseconds (cumulative count 19999968)
100.000% <= 16.127 milliseconds (cumulative count 19999984)
100.000% <= 16.255 milliseconds (cumulative count 20000000)
100.000% <= 16.255 milliseconds (cumulative count 20000000)

Cumulative distribution of latencies:
22.432% <= 0.103 milliseconds (cumulative count 4486416)
54.416% <= 0.207 milliseconds (cumulative count 10883248)
67.326% <= 0.303 milliseconds (cumulative count 13465264)
74.964% <= 0.407 milliseconds (cumulative count 14992784)
79.584% <= 0.503 milliseconds (cumulative count 15916880)
83.228% <= 0.607 milliseconds (cumulative count 16645648)
85.784% <= 0.703 milliseconds (cumulative count 17156896)
87.889% <= 0.807 milliseconds (cumulative count 17577728)
89.447% <= 0.903 milliseconds (cumulative count 17889344)
90.749% <= 1.007 milliseconds (cumulative count 18149872)
91.726% <= 1.103 milliseconds (cumulative count 18345184)
92.591% <= 1.207 milliseconds (cumulative count 18518176)
93.252% <= 1.303 milliseconds (cumulative count 18650400)
93.871% <= 1.407 milliseconds (cumulative count 18774208)
94.360% <= 1.503 milliseconds (cumulative count 18872048)
94.826% <= 1.607 milliseconds (cumulative count 18965120)
95.218% <= 1.703 milliseconds (cumulative count 19043520)
95.605% <= 1.807 milliseconds (cumulative count 19120912)
95.932% <= 1.903 milliseconds (cumulative count 19186400)
96.238% <= 2.007 milliseconds (cumulative count 19247584)
96.497% <= 2.103 milliseconds (cumulative count 19299392)
98.275% <= 3.103 milliseconds (cumulative count 19654928)
99.107% <= 4.103 milliseconds (cumulative count 19821424)
99.542% <= 5.103 milliseconds (cumulative count 19908416)
99.782% <= 6.103 milliseconds (cumulative count 19956432)
99.900% <= 7.103 milliseconds (cumulative count 19980048)
99.956% <= 8.103 milliseconds (cumulative count 19991216)
99.983% <= 9.103 milliseconds (cumulative count 19996544)
99.992% <= 10.103 milliseconds (cumulative count 19998416)
99.996% <= 11.103 milliseconds (cumulative count 19999296)
99.999% <= 12.103 milliseconds (cumulative count 19999824)
99.999% <= 13.103 milliseconds (cumulative count 19999856)
100.000% <= 14.103 milliseconds (cumulative count 19999952)
100.000% <= 15.103 milliseconds (cumulative count 19999968)
100.000% <= 17.103 milliseconds (cumulative count 20000000)

Summary:
  throughput summary: 1637063.12 requests per second
  latency summary (msec):
          avg       min       p50       p95       p99       max
        0.428     0.008     0.191     1.655     3.927    16.255

hina@StarLight:/mnt/d/ObsiRepository/AFTERaLgo/mini-redis$

---------

hina@StarLight:~$ mkdir -p profiles/v0
curl -s "http://127.0.0.1:6060/debug/pprof/profile?seconds=15" -o profiles/v0/cpu.pb.gz
curl -s "http://127.0.0.1:6060/debug/pprof/allocs" -o profiles/v0/allocs.pb.gz
curl -s "http://127.0.0.1:6060/debug/pprof/mutex" -o profiles/v0/mutex.pb.gz

go tool pprof -top -cum -nodecount=15 profiles/v0/cpu.pb.gz
go tool pprof -top -alloc_objects -nodecount=15 profiles/v0/allocs.pb.gz
go tool pprof -top -nodecount=15 profiles/v0/mutex.pb.gz
File: mini-redis
Build ID: e2d19a53a89e01532c4893e10f4baa763e67e906
Type: cpu
Time: 2026-12-21 12:09:18 +08
Duration: 15s, Total samples = 64.82s (432.12%)
Showing nodes accounting for 21.30s, 32.86% of 64.82s total
Dropped 368 nodes (cum <= 0.32s)
Showing top 15 nodes out of 156
      flat  flat%   sum%        cum   cum%
     0.51s  0.79%  0.79%     31.63s 48.80%  mini-redis/internal/server.(*Server).handleConn
     0.01s 0.015%   0.8%     30.19s 46.58%  runtime.mcall
     0.11s  0.17%  0.97%     29.80s 45.97%  runtime.schedule
     0.01s 0.015%  0.99%     29.74s 45.88%  runtime.park_m
     0.27s  0.42%  1.40%     29.10s 44.89%  runtime.findRunnable
    18.92s 29.19% 30.59%     18.92s 29.19%  runtime.futex
     0.04s 0.062% 30.65%     16.13s 24.88%  runtime.futexwakeup
     0.02s 0.031% 30.68%     15.71s 24.24%  runtime.unlock (inline)
     0.40s  0.62% 31.30%     15.69s 24.21%  runtime.unlock2
         0     0% 31.30%     15.69s 24.21%  runtime.unlockWithRank (inline)
     0.48s  0.74% 32.04%     14.86s 22.93%  runtime.unlock2Wake
     0.03s 0.046% 32.09%     11.70s 18.05%  runtime.semawakeup (inline)
     0.01s 0.015% 32.10%     10.91s 16.83%  runtime.injectglist
     0.46s  0.71% 32.81%     10.63s 16.40%  mini-redis/internal/command.(*Router).Execute
     0.03s 0.046% 32.86%      9.62s 14.84%  runtime.injectglist.func1
File: mini-redis
Build ID: e2d19a53a89e01532c4893e10f4baa763e67e906
Type: alloc_objects
Time: 2026-12-21 12:09:33 +08
Showing nodes accounting for 231769869, 100% of 231797978 total
Dropped 55 nodes (cum <= 1158989)
      flat  flat%   sum%        cum   cum%
  55930748 24.13% 24.13%   55930748 24.13%  mini-redis/internal/resp.readNbytes
  33826832 14.59% 38.72%   33826832 14.59%  mini-redis/internal/store.cloneByte (inline)
  33820919 14.59% 53.31%   33820919 14.59%  mini-redis/internal/server.extractArgs
  33446379 14.43% 67.74%  121686868 52.50%  mini-redis/internal/resp.getArrayRESP
  32309741 13.94% 81.68%   32309741 13.94%  bufio.(*Reader).ReadBytes
  29688259 12.81% 94.49%   49991661 21.57%  mini-redis/internal/command.(*Router).SET
  12746945  5.50%   100%   12746945  5.50%  mini-redis/internal/resp.WriteValue
        46 2e-05%   100%   20303402  8.76%  mini-redis/internal/store.(*Store).Set
         0     0%   100%   63533863 27.41%  mini-redis/internal/command.(*Router).Execute
         0     0%   100%   13542202  5.84%  mini-redis/internal/command.(*Router).GET
         0     0%   100%  121686868 52.50%  mini-redis/internal/resp.ReadValue
         0     0%   100%   32309741 13.94%  mini-redis/internal/resp.readLine
         0     0%   100%  231794056   100%  mini-redis/internal/server.(*Server).handleConn
         0     0%   100%   13542202  5.84%  mini-redis/internal/store.(*Store).Get
File: mini-redis
Build ID: e2d19a53a89e01532c4893e10f4baa763e67e906
Type: delay
Time: 2026-12-21 12:09:33 +08
Showing nodes accounting for 1915.42s, 100% of 1915.42s total
Dropped 276 nodes (cum <= 9.58s)
Showing top 15 nodes out of 45
      flat  flat%   sum%        cum   cum%
  1424.87s 74.39% 74.39%   1424.87s 74.39%  runtime.unlock (inline)
   478.49s 24.98% 99.37%    479.81s 25.05%  sync.(*Mutex).Unlock (partial-inline)
    12.06s  0.63%   100%     12.06s  0.63%  runtime._LostContendedRuntimeLock
         0     0%   100%     16.15s  0.84%  bufio.(*Reader).ReadByte
         0     0%   100%     16.15s  0.84%  bufio.(*Reader).fill
         0     0%   100%     16.15s  0.84%  internal/poll.(*FD).Read
         0     0%   100%     20.07s  1.05%  internal/poll.ignoringEINTRIO (inline)
         0     0%   100%    476.71s 24.89%  mini-redis/internal/command.(*Router).Execute
         0     0%   100%    474.65s 24.78%  mini-redis/internal/command.(*Router).Execute-fm
         0     0%   100%    476.46s 24.87%  mini-redis/internal/command.(*Router).SET
         0     0%   100%    474.65s 24.78%  mini-redis/internal/command.(*Router).SET-fm
         0     0%   100%     17.84s  0.93%  mini-redis/internal/resp.ReadValue
         0     0%   100%    478.46s 24.98%  mini-redis/internal/server.(*Server).Serve.func2.gowrap2
         0     0%   100%    502.74s 26.25%  mini-redis/internal/server.(*Server).handleConn
         0     0%   100%    476.37s 24.87%  mini-redis/internal/store.(*Store).Set
hina@StarLight:~$

重新跑了一遍 这里再直接整理讨论一遍吧