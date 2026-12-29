# 延迟初始化（Lazy Initialization）

`NewMatcher` 使用 `sync.OnceValues` 延迟执行 `regexp.Compile`。并发调用 `Match` 也只会编译一次，后续调用共享结果。

初始化错误同样会被保存。若初始化依赖可能暂时不可用的外部资源，且失败后需要重试，就要另行设计重试逻辑。

[查看实现](lazy_initialization.go) · [查看测试](lazy_initialization_test.go)

在仓库根目录运行

```sh
go test -v ./lazy_initialization
```
