# 取消模式（Cancellation）

`Watch` 使用上下文管理订阅的生命周期。关闭事件通道表示数据已处理完，取消上下文则通过 `context.Cause` 保留停止原因。

多个订阅可以共用一个上下文。取消只能发出通知，耗时的事件处理函数也需要配合检查上下文。

[查看实现](cancellation.go) · [查看测试](cancellation_test.go)

在仓库根目录运行

```sh
go test -v ./cancellation
```
