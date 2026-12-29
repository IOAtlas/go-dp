# 通道桥接模式（Bridge Channel）

`Bridge` 从外层通道取得一条数据流，读完后再取下一条。即使第二批数据先准备好，也会排在第一批之后。

每批的生产者都应关闭自己的通道。若需要同时读取所有输入，可使用 Fan-In。

[查看实现](bridge_channel.go) · [查看测试](bridge_channel_test.go)

在仓库根目录运行

```sh
go test -v ./bridge_channel
```
