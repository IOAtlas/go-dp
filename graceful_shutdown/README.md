# 优雅关闭模式（Graceful Shutdown）

`Service.Start` 在互斥锁内检查关闭状态并登记任务。`Shutdown` 用同一把锁停止接单，随后等待所有已登记的任务完成。

超过截止时间后，调用方可以停止等待。已启动的任务仍会继续执行，再次调用 `Shutdown` 可以继续等待同一个完成信号。

[查看实现](graceful_shutdown.go) · [查看测试](graceful_shutdown_test.go)

在仓库根目录运行

```sh
go test -v ./graceful_shutdown
```
