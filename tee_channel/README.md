# 通道复制模式（Tee Channel）

`Tee` 把每个值交给两个分支各一次。先完成发送的分支会临时设为 `nil`，让下一次 `select` 只向另一个分支发送。

两个分支需同时消费。慢分支会拖慢整个流，若提前退出应取消上下文。通道按值传递，切片等引用数据仍共享底层存储。

[查看实现](tee_channel.go) · [查看测试](tee_channel_test.go)

在仓库根目录运行

```sh
go test -v ./tee_channel
```
