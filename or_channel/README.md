# 通道合并等待模式（Or-Channel）

`Any` 把多个一次性信号合并为一个关闭通知。任一输入有值或关闭后，`sync.Once` 保证输出只关闭一次，其他监听协程随即退出。

这适用于多个停止条件。若需要保留各路输入的全部数据，请使用 Fan-In。

[查看实现](or_channel.go) · [查看测试](or_channel_test.go)

在仓库根目录运行

```sh
go test -v ./or_channel
```
