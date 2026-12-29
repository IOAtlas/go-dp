# 工作池模式（Worker Pool）

`Start` 启动固定数量的 worker，共同从一个任务通道领取工作。一个 worker 可以连续处理多条工单，结果按完成顺序返回。

生产者负责关闭任务通道。所有 worker 退出后，协调协程再关闭结果通道。提前停止消费时需要取消上下文。

[查看实现](worker_pool.go) · [查看测试](worker_pool_test.go)

在仓库根目录运行

```sh
go test -v ./worker_pool
```
