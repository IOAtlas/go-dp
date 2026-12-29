# 函数适配器（Functional Adapter）

`HandlerFunc` 底层是函数类型，通过定义 `Handle` 方法满足 `Handler` 接口。调用者可以传入一个函数或闭包，无需为每种处理逻辑再定义结构体。

`Dispatch` 只依赖接口，依次分发消息并在首次出错时停止。标准库中的 `http.HandlerFunc` 也使用这种写法。

[查看实现](functional_adapter.go) · [查看测试](functional_adapter_test.go)

在仓库根目录运行

```sh
go test -v ./functional_adapter
```
