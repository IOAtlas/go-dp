# 编译期接口检查（Compile-Time Interface Check）

`var _ io.Writer = (*Counter)(nil)` 要求编译器检查 `*Counter` 的方法集。如果 `Write` 的签名被改错，编译时就能发现。

`Write` 使用指针接收者以更新累计值，因此检查的是指针类型。测试通过 `io.Copy` 将实际数据写入计数器。

[查看实现](compile_time_interface_check.go) · [查看测试](compile_time_interface_check_test.go)

在仓库根目录运行

```sh
go test -v ./compile_time_interface_check
```
