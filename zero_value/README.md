# 零值可用设计（Zero Value）

`var counts Counter` 声明后就可以调用方法。读取尚未初始化的 map 会得到零值，第一次写入时才需要创建 map。

这样即使结构体作为其他类型的字段使用，也不依赖构造函数。此例适用于单协程，多个协程共享时需同步访问。

[查看实现](zero_value.go) · [查看测试](zero_value_test.go)

在仓库根目录运行

```sh
go test -v ./zero_value
```
