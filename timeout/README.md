# 超时模式（Timeout）

`Receive` 用 `context.WithTimeout` 给一次接收设置时间上限。若父上下文更早取消，等待也会提前结束。

调用方可以区分超时、主动取消和上游关闭。`defer cancel()` 在提前收到数据时也能释放计时器资源。

[查看实现](timeout.go) · [查看测试](timeout_test.go)

在仓库根目录运行

```sh
go test -v ./timeout
```
