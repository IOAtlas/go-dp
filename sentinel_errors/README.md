# 哨兵错误（Sentinel Errors）

`ErrNotFound` 在包级别创建一次。调用方使用 `errors.Is` 判断查询失败的原因，即使外层添加了错误信息也能匹配。

空字符串可能是合法值，因此 `Lookup` 用 map 的第二个返回值判断键是否存在。

[查看实现](sentinel_errors.go) · [查看测试](sentinel_errors_test.go)

在仓库根目录运行

```sh
go test -v ./sentinel_errors
```
