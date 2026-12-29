# 类型断言（Type Assertion）

`WriteLine` 只要求目标实现 `io.Writer`。写入成功并且目标额外实现了 `Flush() error` 时，再主动刷新。

用双返回值断言检查可选能力。对于没有刷新方法的普通缓冲区，断言失败后可以正常返回。

[查看实现](type_assertion.go) · [查看测试](type_assertion_test.go)

在仓库根目录运行

```sh
go test -v ./type_assertion
```
