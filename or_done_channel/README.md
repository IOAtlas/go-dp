# 通道取消模式（Or-Done Channel）

`OrDone` 给只读数据流加上一条退出路径。等待上游数据和向下游发送数据时，都要同时监听 `done`。

关闭 `done` 会停止转发。若上游也有生产协程，需要让它观察同一个取消信号。

[查看实现](or_done_channel.go) · [查看测试](or_done_channel_test.go)

在仓库根目录运行

```sh
go test -v ./or_done_channel
```
