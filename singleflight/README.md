# 重复请求合并（Singleflight）

`Catalog.Price` 用商品编号作为 `singleflight.Group` 的键。首个请求负责查询，同一时刻到达的相同请求共享结果和错误。

合并只覆盖正在执行的请求。查询完成后，再查同一商品会重新调用数据源。

[查看实现](singleflight.go) · [查看测试](singleflight_test.go)

在仓库根目录运行

```sh
go test -v ./singleflight
```
