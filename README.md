### mini-redis 使用Go语言实现KV CACHE，使用Go语言中的Go Goroutine 并发模型，通过锁解决并发问题/
###### 支持命令
现包括PING、ECHO、GET、SET、DEL、EXISTS，以及 COMMAND/CLIENT/CONFIG

#### 架构：
mini-redis
    /cmd/server 负责启动服务，接收遵循RESP协议的请求并处理，返回结果
    /internal
        /command 负责实现Args参数的接受，并把任务分配给对应函数。
                 当前架构的handler函数就放在command/router里
        /resp 负责把缓冲读写里的字节读取出来，并根据RESP协议把错误记录，把正确格式的输入转成结构体传给调取对象，如server
        /server 负责实现Server，以handler函数作为入参函数，设置为server的任务处理函数。 
                Server负责接收连接请求，并使用任务处理的函数来处理连接请求发送的内容。
                Server还支持优雅退出，写缓冲。
        /store  负责数据在内存中的存储 设置了读写锁 防止并发问题

#### 调用链路 ： 
Client -> server -> resp -> command/router -> store

#### 使用
快速开始 go build -o bin/mini-redis ./cmd/server
运行 终端1 : ./bin/mini-redis 终端2 : redis-cli -p 6380
测试 make check
差分测试命令 REAL_REDIS_ADDR=127.0.0.1:6379 go test -race -v -run TestDiffAgainstRealRedis ./internal/server

#### 相关报告
- [差分测试报告（38 项 0 diffs）](./DIFF_REPORT.md)
- [基准压测报告（v0 对比真 Redis 7）](./BENCHMARK.md)