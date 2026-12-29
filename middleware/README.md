# 中间件模式（Middleware）

`WithHeader` 接收一个 `http.Handler`，在调用下游之前写入响应头。业务处理器只负责生成响应内容。

多层中间件可以依次包装同一个处理器。测试用 `httptest` 在内存中发起请求，检查两层响应头和原始响应体。

[查看实现](middleware.go) · [查看测试](middleware_test.go)

在仓库根目录运行

```sh
go test -v ./middleware
```
