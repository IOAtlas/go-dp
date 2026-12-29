# 异步结果模式（Future / Promise）

`Async` 在后台计算结果，写好值和错误后关闭 `done`。关闭通道能唤醒所有等待者，每个等待者都能读到同一份结果。

`Await` 的上下文只控制本次等待。调用方放弃等待后，后台任务仍能完成并保存结果。

[查看实现](future_promise.go) · [查看测试](future_promise_test.go)

在仓库根目录运行

```sh
go test -v ./future_promise
```
