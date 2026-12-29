# 自定义错误类型（Custom Error Types）

`StockError` 同时提供可读的错误信息和结构化的库存数据。调用方使用 `errors.As` 提取具体错误，再决定向用户推荐多少件商品。

返回错误时使用 `*StockError`，因此测试中将一个 `*StockError` 变量的地址传给 `errors.As`。

[查看实现](custom_error_types.go) · [查看测试](custom_error_types_test.go)

在仓库根目录运行

```sh
go test -v ./custom_error_types
```
