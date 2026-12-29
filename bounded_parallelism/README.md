# 有界并行模式（Bounded Parallelism）

`Map` 用 `errgroup.Group.SetLimit` 指定最大并发数。达到上限时，提交方等待已有任务释放名额，避免为整个批次一次性创建所有协程。

每个任务写入自己的结果位置。遇到错误时停止派发新任务，已启动的任务可以通过上下文退出。

[查看实现](bounded_parallelism.go) · [查看测试](bounded_parallelism_test.go)

在仓库根目录运行

```sh
go test -v ./bounded_parallelism
```
