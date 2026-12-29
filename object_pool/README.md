# 对象池模式（Object Pool）

`Format` 从 `sync.Pool` 借用 `bytes.Buffer`，生成独立字符串后清空并归还缓冲区。返回的字符串不受后续写入影响。

运行时可能随时清理池中的对象，因此池只用于减少临时分配。它不保证复用，也不能限制打开的连接数量。

[查看实现](object_pool.go) · [查看测试](object_pool_test.go)

在仓库根目录运行

```sh
go test -v ./object_pool
```
