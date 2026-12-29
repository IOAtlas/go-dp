# 限流模式（Rate Limiting）

`Process` 立即处理第一条请求，之后每个时钟节拍最多放行一条。它适合平滑发送一批请求，不会为长时间空闲积攒额度。

间隔限制的是启动频率。若要限制同时执行的任务数，请参看有界并行模式。

[查看实现](rate_limiting.go) · [查看测试](rate_limiting_test.go)

在仓库根目录运行

```sh
go test -v ./rate_limiting
```
