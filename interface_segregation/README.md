# 接口隔离（Interface Segregation）

`Report` 只依赖 `Reader`，`Update` 只依赖 `Writer`。完整的存储接口 `Store` 可以嵌入两者，用于确实需要读写的场景。

测试中的只读快照只实现一个方法，就能参与报表生成。这样接口大小由调用方的实际需要决定。

[查看实现](interface_segregation.go) · [查看测试](interface_segregation_test.go)

在仓库根目录运行

```sh
go test -v ./interface_segregation
```
