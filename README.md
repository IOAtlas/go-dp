# Go 设计模式速查

这里收录了 24 个 Go 设计模式示例，可以按分类查看说明、源码和测试。

## 分类导航

| 分类编号 | 分类 | 英文名 | 关注点 | 示例数 |
| --- | --- | --- | --- | ---: |
| 1 | [创建型模式](#创建型模式) | Creational Patterns | 如何创建和复用对象 | 6 |
| 2 | [结构型模式](#结构型模式) | Structural Patterns | 如何组合对象和接口 | 7 |
| 3 | [行为型模式](#行为型模式) | Behavioral Patterns | 如何分配职责、协调对象之间的交互 | 11 |
| 4 | 并发模式 | Concurrency Patterns | 如何协调并发任务 | 0 |
| 5 | Go 惯用法 | Go Idioms | 如何用 Go 的语言特性解决常见问题 | 0 |

点击模式名称查看说明，点击「源码」查看实现，点击「测试」查看调用方式和预期结果。

## 创建型模式

| 模式说明 | 英文名 | 示例场景 | 快捷链接 |
| --- | --- | --- | --- |
| [简单工厂模式](simple_factory/README.md) | Simple Factory | 按参数选择返回 `Hi` 或 `Hello` 的实现 | [源码](simple_factory/simple.go) · [测试](simple_factory/simple_test.go) |
| [单例模式](singleton/README.md) | Singleton | 让多个 goroutine 取得同一个实例 | [源码](singleton/singleton.go) · [测试](singleton/singleton_test.go) |
| [工厂方法模式](factory_method/README.md) | Factory Method | 替换工厂，创建加法或减法运算器 | [源码](factory_method/factorymethod.go) · [测试](factory_method/factorymethod_test.go) |
| [抽象工厂模式](abstract_factory/README.md) | Abstract Factory | 为订单和明细统一选择关系数据库或 XML 存储 | [源码](abstract_factory/abstractfactory.go) · [测试](abstract_factory/abstractfactory_test.go) |
| [生成器模式](builder/README.md) | Builder | 用相同的构建步骤得到字符串 `"123"` 或整数 `6` | [源码](builder/builder.go) · [测试](builder/builder_test.go) |
| [原型模式](prototype/README.md) | Prototype | 从原型管理器取出对象并克隆 | [源码](prototype/prototype.go) · [测试](prototype/prototype_test.go) |

## 结构型模式

| 模式说明 | 英文名 | 示例场景 | 快捷链接 |
| --- | --- | --- | --- |
| [外观模式](facade/README.md) | Facade | 用一次调用依次运行 A、B 两个模块 | [源码](facade/facade.go) · [测试](facade/facade_test.go) |
| [适配器模式](adapter/README.md) | Adapter | 将 `Request()` 调用转发给 `SpecificRequest()` | [源码](adapter/adapter.go) · [测试](adapter/adapter_test.go) |
| [代理模式](proxy/README.md) | Proxy | 在调用真实对象的 `Do` 方法前后插入处理逻辑 | [源码](proxy/proxy.go) · [测试](proxy/proxy_test.go) |
| [组合模式](composite/README.md) | Composite | 用同一接口打印树中的分支和叶子节点 | [源码](composite/composite.go) · [测试](composite/composite_test.go) |
| [享元模式](flyweight/README.md) | Flyweight | 让多个查看器共享同一张图片对象 | [源码](flyweight/flyweight.go) · [测试](flyweight/flyweight_test.go) |
| [装饰模式](decorator/README.md) | Decorator | 在原有计算上依次叠加加法和乘法 | [源码](decorator/decorator.go) · [测试](decorator/decorator_test.go) |
| [桥接模式](bridge/README.md) | Bridge | 独立组合消息优先级和发送渠道（短信或邮件） | [源码](bridge/bridge.go) · [测试](bridge/bridge_test.go) |

## 行为型模式

| 模式说明 | 英文名 | 示例场景 | 快捷链接 |
| --- | --- | --- | --- |
| [中介者模式](mediator/README.md) | Mediator | 协调光驱、CPU、显卡和声卡处理音视频数据 | [源码](mediator/mediator.go) · [测试](mediator/mediator_test.go) |
| [观察者模式](observer/README.md) | Observer | 内容更新时通知所有订阅读者 | [源码](observer/observer.go) · [测试](observer/observer_test.go) |
| [命令模式](command/README.md) | Command | 将开机和重启命令绑定到不同的机箱按钮 | [源码](command/command.go) · [测试](command/command_test.go) |
| [迭代器模式](iterator/README.md) | Iterator | 通过迭代器依次读取数字序列 | [源码](iterator/iterator.go) · [测试](iterator/iterator_test.go) |
| [模板方法模式](template_method/README.md) | Template Method | 让 HTTP 和 FTP 下载器共用下载流程 | [源码](template_method/templatemethod.go) · [测试](template_method/templatemethod_test.go) |
| [策略模式](strategy/README.md) | Strategy | 在现金支付和银行支付之间切换 | [源码](strategy/strategy.go) · [测试](strategy/strategy_test.go) |
| [状态模式](state/README.md) | State | 让 `Next()` 在一周七天之间循环切换 | [源码](state/state.go) · [测试](state/state_test.go) |
| [备忘录模式](memento/README.md) | Memento | 保存并恢复游戏角色的生命值和魔法值 | [源码](memento/memento.go) · [测试](memento/memento_test.go) |
| [解释器模式](interpreter/README.md) | Interpreter | 解析加减法表达式并求值 | [源码](interpreter/interpreter.go) · [测试](interpreter/interpreter_test.go) |
| [职责链模式](chain_of_responsibility/README.md) | Chain of Responsibility | 按费用金额逐级转交审批请求 | [源码](chain_of_responsibility/chain.go) · [测试](chain_of_responsibility/chain_test.go) |
| [访问者模式](visitor/README.md) | Visitor | 为所有客户提供服务，只分析企业客户 | [源码](visitor/visitor.go) · [测试](visitor/visitor_test.go) |

## 元数据索引

根目录的 [meta.json](meta.json) 按目录名的字母顺序列出所有模式，包含中英文名称、中英文分类和相对路径。并发模式和 Go 惯用法已预留分类编号，当前尚未收录示例。

新增或修改模式时，编辑对应目录的 `meta.json`，其中 `category` 使用[分类导航](#分类导航)中的数字编号。以[简单工厂模式](simple_factory/meta.json)为例：

```json
{
  "name": "Simple Factory",
  "name_zh": "简单工厂模式",
  "category": 1
}
```

在仓库根目录运行[生成脚本](scripts/generate_meta.go)，即可将分类编号转换为中英文名称并更新根目录的索引：

```sh
go run scripts/generate_meta.go
```

## 来源与致谢

- 代码和测试来自 [senghoo/golang-design-pattern](https://github.com/senghoo/golang-design-pattern)（[版本 `e9d687a`](https://github.com/senghoo/golang-design-pattern/tree/e9d687a5411f31db2a5d7229f94fb4c6c73163d3)）。
- 文档采用了 [PR #34](https://github.com/senghoo/golang-design-pattern/pull/34) 的修订。
