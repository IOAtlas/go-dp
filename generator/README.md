# 数据生成器模式（Generator）

`Range(ctx, start, end)` 向通道发送左闭右开区间内的整数。接收方每读一次，生成器才有机会发送下一个值，无需先构建整个切片。

读到末尾时生成器关闭通道。若只取前几个值，调用方应取消上下文，避免生成器一直等待接收方。

[查看实现](generator.go) · [查看测试](generator_test.go)

在仓库根目录运行

```sh
go test -v ./generator
```
