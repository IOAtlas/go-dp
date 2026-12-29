# 函数式选项模式（Functional Options）

`NewClient` 先设置默认值，再依次应用调用方传入的选项。`WithTimeout` 和 `WithRetries` 分别负责自己的校验，调用者只传需要调整的部分。

如果多次指定同一选项，以最后一次有效设置为准。任何选项返回错误都会中止创建。

[查看实现](functional_options.go) · [查看测试](functional_options_test.go)

在仓库根目录运行

```sh
go test -v ./functional_options
```
