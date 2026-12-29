# 依赖注入（Dependency Injection）

`NewService` 从外部接收一个 `Notifier`，订单服务只关心何时通知、发送什么内容。具体通过邮件还是其他渠道发送，由组装服务的代码决定。

测试注入一个记录消息的实现，可以检查发送内容和错误传递，无需访问真实服务。

[查看实现](dependency_injection.go) · [查看测试](dependency_injection_test.go)

在仓库根目录运行

```sh
go test -v ./dependency_injection
```
