# 上下文传递（Context Propagation）

`Handle` 为当前请求添加请求编号，然后把派生的上下文交给下游。父上下文的截止时间和取消信号会沿调用链传递。

使用包内私有键类型可以避免与其他包的键冲突。只把跨调用的请求元数据放在上下文中，普通业务参数仍显式传递。

[查看实现](context_propagation.go) · [查看测试](context_propagation_test.go)

在仓库根目录运行

```sh
go test -v ./context_propagation
```
