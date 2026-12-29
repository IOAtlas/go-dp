# 延迟资源清理（Defer Cleanup）

`ReadAndClose` 接管传入的 `io.ReadCloser`，在方法返回前自动关闭。正常读取和读取失败共用同一条清理路径。

延迟函数通过具名返回值和 `errors.Join` 保留关闭错误，调用方可以分别检查读取与关闭时发生的问题。

[查看实现](defer_cleanup.go) · [查看测试](defer_cleanup_test.go)

在仓库根目录运行

```sh
go test -v ./defer_cleanup
```
