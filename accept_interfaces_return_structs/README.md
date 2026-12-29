# 接收接口，返回结构体（Accept Interfaces, Return Structs）

`Analyze` 只需要读取文本，因此参数使用 `io.Reader`。字符串、字节缓冲区和文件都能直接传入。

返回的 `Stats` 明确提供行数和单词数，调用方无需额外的接口或类型断言。扫描失败时返回错误，避免使用不完整的统计结果。

[查看实现](accept_interfaces_return_structs.go) · [查看测试](accept_interfaces_return_structs_test.go)

在仓库根目录运行

```sh
go test -v ./accept_interfaces_return_structs
```
