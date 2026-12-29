# 并发任务组与错误处理（ErrGroup）

`FetchAll` 用 `errgroup.WithContext` 并行查询多个数据源。每个任务只写自己对应的切片位置，返回结果保持输入顺序。

首个非空错误会取消组内上下文。其他任务需要主动响应取消，`Wait` 会等所有任务退出后再返回。

[查看实现](errgroup.go) · [查看测试](errgroup_test.go)

在仓库根目录运行

```sh
go test -v ./errgroup
```
