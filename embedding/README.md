# 结构体嵌入（Embedding）

`Log` 嵌入 `bytes.Buffer`，可以直接使用其 `WriteString`、`String` 和 `Reset` 等方法。`Line` 只需要实现追加换行符的逻辑。

嵌入会把内层方法提升到外层的方法集中。若不希望调用者直接操作缓冲区，应使用具名字段。

[查看实现](embedding.go) · [查看测试](embedding_test.go)

在仓库根目录运行

```sh
go test -v ./embedding
```
