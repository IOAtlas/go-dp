# 信号量模式（Semaphore）

`Budget.Do` 用加权信号量管理一组共享额度。小任务申请一个名额，大任务可以一次申请多个。申请的额度超过总量时直接报错。

获取额度后立即安排 `defer Release`，即使任务返回错误也能归还额度。等待者可通过上下文取消申请。

[查看实现](semaphore.go) · [查看测试](semaphore_test.go)

在仓库根目录运行

```sh
go test -v ./semaphore
```
