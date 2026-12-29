# Go 设计模式与编程惯用法

这里收录了 64 个 Go 示例，包括 24 个经典设计模式、20 个并发模式和 20 个 Go 惯用法。

## 分类导航

| 分类编号 | 分类 | 英文名 | 关注点 | 示例数 |
| --- | --- | --- | --- | ---: |
| 1 | [创建型模式](#创建型模式) | Creational Patterns | 如何创建和复用对象 | 6 |
| 2 | [结构型模式](#结构型模式) | Structural Patterns | 如何组合对象和接口 | 7 |
| 3 | [行为型模式](#行为型模式) | Behavioral Patterns | 如何分配职责、协调对象之间的交互 | 11 |
| 4 | [并发模式](#并发模式) | Concurrency Patterns | 如何协调并发任务 | 20 |
| 5 | [Go 惯用法](#go-惯用法) | Go Idioms | 如何用 Go 的语言特性解决常见问题 | 20 |

点击模式名称查看说明，点击「源码」查看实现，点击「测试」查看调用方式和预期结果。

## 运行示例

使用 Go 1.25 或更高版本，在仓库根目录执行以下命令。首次运行会按需下载 [golang.org/x/sync](https://pkg.go.dev/golang.org/x/sync)。

```sh
go test -v ./worker_pool          # 运行工作池示例
go test ./...                     # 运行全部测试
go test -race ./...               # 检查数据竞争
```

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

## 并发模式

| 模式说明 | 英文名 | 示例场景 | 快捷链接 |
| --- | --- | --- | --- |
| [数据生成器模式](generator/README.md) | Generator | 按需生成一段连续序号 | [源码](generator/generator.go) · [测试](generator/generator_test.go) |
| [通道取消模式](or_done_channel/README.md) | Or-Done Channel | 让阻塞的通道读写响应取消 | [源码](or_done_channel/or_done_channel.go) · [测试](or_done_channel/or_done_channel_test.go) |
| [通道复制模式](tee_channel/README.md) | Tee Channel | 将同一条数据分别发给两个消费者 | [源码](tee_channel/tee_channel.go) · [测试](tee_channel/tee_channel_test.go) |
| [通道桥接模式](bridge_channel/README.md) | Bridge Channel | 按顺序拼接多批数据流 | [源码](bridge_channel/bridge_channel.go) · [测试](bridge_channel/bridge_channel_test.go) |
| [限流模式](rate_limiting/README.md) | Rate Limiting | 限制批量请求的启动频率 | [源码](rate_limiting/rate_limiting.go) · [测试](rate_limiting/rate_limiting_test.go) |
| [重复请求合并](singleflight/README.md) | Singleflight | 合并同时查询同一商品的请求 | [源码](singleflight/singleflight.go) · [测试](singleflight/singleflight_test.go) |
| [并发任务组与错误处理](errgroup/README.md) | ErrGroup | 任一查询失败时取消其余查询 | [源码](errgroup/errgroup.go) · [测试](errgroup/errgroup_test.go) |
| [异步结果模式](future_promise/README.md) | Future / Promise | 启动一次计算，按需多次读取结果 | [源码](future_promise/future_promise.go) · [测试](future_promise/future_promise_test.go) |
| [超时模式](timeout/README.md) | Timeout | 给等待结果的操作设置截止时间 | [源码](timeout/timeout.go) · [测试](timeout/timeout_test.go) |
| [有界并行模式](bounded_parallelism/README.md) | Bounded Parallelism | 限制同时执行的图片处理任务数 | [源码](bounded_parallelism/bounded_parallelism.go) · [测试](bounded_parallelism/bounded_parallelism_test.go) |
| [工作池模式](worker_pool/README.md) | Worker Pool | 用固定数量的工人协程处理工单 | [源码](worker_pool/worker_pool.go) · [测试](worker_pool/worker_pool_test.go) |
| [流水线模式](pipeline/README.md) | Pipeline | 串联去空格和转大写两个步骤 | [源码](pipeline/pipeline.go) · [测试](pipeline/pipeline_test.go) |
| [扇出模式](fan_out/README.md) | Fan-Out | 把同一队列的任务分给多个消费者 | [源码](fan_out/fan_out.go) · [测试](fan_out/fan_out_test.go) |
| [扇入模式](fan_in/README.md) | Fan-In | 将多个来源的事件汇入同一通道 | [源码](fan_in/fan_in.go) · [测试](fan_in/fan_in_test.go) |
| [取消模式](cancellation/README.md) | Cancellation | 让一组后台任务响应同一取消原因 | [源码](cancellation/cancellation.go) · [测试](cancellation/cancellation_test.go) |
| [信号量模式](semaphore/README.md) | Semaphore | 让不同任务按需占用共享资源额度 | [源码](semaphore/semaphore.go) · [测试](semaphore/semaphore_test.go) |
| [通道合并等待模式](or_channel/README.md) | Or-Channel | 任一停止信号到达就结束等待 | [源码](or_channel/or_channel.go) · [测试](or_channel/or_channel_test.go) |
| [心跳模式](heartbeat/README.md) | Heartbeat | 在后台任务等待工作时发出存活信号 | [源码](heartbeat/heartbeat.go) · [测试](heartbeat/heartbeat_test.go) |
| [优雅关闭模式](graceful_shutdown/README.md) | Graceful Shutdown | 停止接收新任务，等待已有任务完成 | [源码](graceful_shutdown/graceful_shutdown.go) · [测试](graceful_shutdown/graceful_shutdown_test.go) |
| [发布订阅模式](pub_sub/README.md) | Pub/Sub | 按主题向订阅者广播事件 | [源码](pub_sub/pub_sub.go) · [测试](pub_sub/pub_sub_test.go) |

## Go 惯用法

| 模式说明 | 英文名 | 示例场景 | 快捷链接 |
| --- | --- | --- | --- |
| [中间件模式](middleware/README.md) | Middleware | 为 HTTP 处理器统一添加响应头 | [源码](middleware/middleware.go) · [测试](middleware/middleware_test.go) |
| [表驱动测试](table_driven_tests/README.md) | Table-Driven Tests | 用一张用例表测试端口号的取值边界 | [源码](table_driven_tests/table_driven_tests.go) · [测试](table_driven_tests/table_driven_tests_test.go) |
| [接收接口，返回结构体](accept_interfaces_return_structs/README.md) | Accept Interfaces, Return Structs | 从任意可读输入生成文本统计结果 | [源码](accept_interfaces_return_structs/accept_interfaces_return_structs.go) · [测试](accept_interfaces_return_structs/accept_interfaces_return_structs_test.go) |
| [零值可用设计](zero_value/README.md) | Zero Value | 直接声明计数器并按键累加 | [源码](zero_value/zero_value.go) · [测试](zero_value/zero_value_test.go) |
| [哨兵错误](sentinel_errors/README.md) | Sentinel Errors | 用固定错误区分缺失的键和空值 | [源码](sentinel_errors/sentinel_errors.go) · [测试](sentinel_errors/sentinel_errors_test.go) |
| [自定义错误类型](custom_error_types/README.md) | Custom Error Types | 从错误中读取库存和请求数量 | [源码](custom_error_types/custom_error_types.go) · [测试](custom_error_types/custom_error_types_test.go) |
| [接口隔离](interface_segregation/README.md) | Interface Segregation | 只授予报表生成器所需的读取能力 | [源码](interface_segregation/interface_segregation.go) · [测试](interface_segregation/interface_segregation_test.go) |
| [延迟初始化](lazy_initialization/README.md) | Lazy Initialization | 首次匹配时编译正则表达式 | [源码](lazy_initialization/lazy_initialization.go) · [测试](lazy_initialization/lazy_initialization_test.go) |
| [对象池模式](object_pool/README.md) | Object Pool | 复用格式化日志的临时缓冲区 | [源码](object_pool/object_pool.go) · [测试](object_pool/object_pool_test.go) |
| [泛型约束](generic_constraints/README.md) | Generic Constraints | 让求和函数支持自定义数值类型 | [源码](generic_constraints/generic_constraints.go) · [测试](generic_constraints/generic_constraints_test.go) |
| [函数式选项模式](functional_options/README.md) | Functional Options | 按需设置客户端超时和重试次数 | [源码](functional_options/functional_options.go) · [测试](functional_options/functional_options_test.go) |
| [依赖注入](dependency_injection/README.md) | Dependency Injection | 为订单服务注入可替换的通知渠道 | [源码](dependency_injection/dependency_injection.go) · [测试](dependency_injection/dependency_injection_test.go) |
| [错误包装](error_wrapping/README.md) | Error Wrapping | 为配置读取错误补充文件路径并保留原因 | [源码](error_wrapping/error_wrapping.go) · [测试](error_wrapping/error_wrapping_test.go) |
| [结构体嵌入](embedding/README.md) | Embedding | 为内存缓冲区增加按行写入的方法 | [源码](embedding/embedding.go) · [测试](embedding/embedding_test.go) |
| [上下文传递](context_propagation/README.md) | Context Propagation | 让下游操作收到请求编号和取消信号 | [源码](context_propagation/context_propagation.go) · [测试](context_propagation/context_propagation_test.go) |
| [延迟资源清理](defer_cleanup/README.md) | Defer Cleanup | 读取完成或中途出错时都关闭数据源 | [源码](defer_cleanup/defer_cleanup.go) · [测试](defer_cleanup/defer_cleanup_test.go) |
| [编译期接口检查](compile_time_interface_check/README.md) | Compile-Time Interface Check | 在编译时确认字节计数器满足 io.Writer | [源码](compile_time_interface_check/compile_time_interface_check.go) · [测试](compile_time_interface_check/compile_time_interface_check_test.go) |
| [类型断言](type_assertion/README.md) | Type Assertion | 在写入后按需刷新缓冲区 | [源码](type_assertion/type_assertion.go) · [测试](type_assertion/type_assertion_test.go) |
| [类型分支](type_switch/README.md) | Type Switch | 按动态类型解析文本和字节数据 | [源码](type_switch/type_switch.go) · [测试](type_switch/type_switch_test.go) |
| [函数适配器](functional_adapter/README.md) | Functional Adapter | 将普通函数适配成消息处理接口 | [源码](functional_adapter/functional_adapter.go) · [测试](functional_adapter/functional_adapter_test.go) |

## 元数据索引

根目录的 [meta.json](meta.json) 按目录名的字母顺序列出所有示例，包含中英文名称、中英文分类和相对路径。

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

- 24 个经典设计模式的代码和测试基于 [senghoo/golang-design-pattern](https://github.com/senghoo/golang-design-pattern)（[版本 `e9d687a`](https://github.com/senghoo/golang-design-pattern/tree/e9d687a5411f31db2a5d7229f94fb4c6c73163d3)）。
- 经典模式的文档采用了 [PR #34](https://github.com/senghoo/golang-design-pattern/pull/34) 的修订。
- 并发模式和 Go 惯用法是本仓库新增的示例。
