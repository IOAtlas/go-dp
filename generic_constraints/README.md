# 泛型约束（Generic Constraints）

`Number` 通过类型集合限制可用的底层类型。`~int64` 允许 `type Cents int64` 这类具名类型参与求和，返回值仍保留原类型。

编译器能确认集合中的每一种类型都支持加法。空切片直接返回该类型的零值。

[查看实现](generic_constraints.go) · [查看测试](generic_constraints_test.go)

在仓库根目录运行

```sh
go test -v ./generic_constraints
```
