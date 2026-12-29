# 表驱动测试（Table-Driven Tests）

`ParsePort` 把文本转换为 1 到 65535 之间的端口号。测试把输入、期望值和是否出错放进结构体切片，使用 `t.Run` 分别执行。

新增边界情况时只需加一行。运行 `go test -v ./table_driven_tests -run TestParsePort/zero` 可以单独查看零值用例。

[查看实现](table_driven_tests.go) · [查看测试](table_driven_tests_test.go)

在仓库根目录运行

```sh
go test -v ./table_driven_tests
```
