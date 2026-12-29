# 错误包装（Error Wrapping）

`ReadConfig` 使用 `fmt.Errorf` 的 `%w` 包装读取错误。日志能显示操作和路径，调用方仍可通过 `errors.Is` 判断文件是否存在。

测试使用内存文件系统，同时验证 `errors.As` 可以提取底层的 `*fs.PathError`。

[查看实现](error_wrapping.go) · [查看测试](error_wrapping_test.go)

在仓库根目录运行

```sh
go test -v ./error_wrapping
```
