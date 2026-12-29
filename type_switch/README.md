# 类型分支（Type Switch）

`Text` 使用类型分支接收字符串、字节切片或空值。在单一类型的分支内，变量已经具备对应的静态类型。

未知类型会返回带类型信息的错误，避免把不支持的值误当成空文本。

[查看实现](type_switch.go) · [查看测试](type_switch_test.go)

在仓库根目录运行

```sh
go test -v ./type_switch
```
