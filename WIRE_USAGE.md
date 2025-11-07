# Wire.NewSet 使用指南

## 什么是 wire.NewSet？

`wire.NewSet` 是 Google Wire 中用于将多个 provider 函数组合成一个 provider set 的功能。它可以帮助你：

1. **组织相关的 provider**：将同一层的 provider 组合在一起
2. **代码复用**：在多个 `wire.Build` 中重用相同的 provider 组合
3. **模块化管理**：使依赖注入配置更加清晰和可维护

## 基本用法

### 1. 创建 Provider Set

```go
// 将相关的 provider 组合成一个 set
var DaoProviderSet = wire.NewSet(
    dao.NewDaoService,
    dao.NewUserService,
)
```

### 2. 在 wire.Build 中使用

```go
func InitializeApiService() (*service.ApiService, error) {
    wire.Build(
        DaoProviderSet,  // 直接使用整个 set
        biz.NewBizService,
        service.NewApiService,
    )
    return nil, nil
}
```

### 3. 组合多个 Set

```go
// Set 可以包含其他 Set
var StuProviderSet = wire.NewSet(
    DaoProviderSet,      // 包含其他 set
    biz.NewBizService,
    service.NewApiService,
)
```

## 实际示例

### 按层次组织（推荐）

```go
// DAO 层
var DaoProviderSet = wire.NewSet(
    dao.NewDaoService,
    dao.NewUserService,
)

// 业务逻辑层
var BizProviderSet = wire.NewSet(
    biz.NewBizService,
    biz.NewUserBiz,
)

// 服务层
var ServiceProviderSet = wire.NewSet(
    service.NewApiService,
    service.NewUserService,
)
```

### 按功能模块组织

```go
// 学生相关功能
var StuProviderSet = wire.NewSet(
    DaoProviderSet,
    biz.NewBizService,
    service.NewApiService,
)

// 用户相关功能
var UserProviderSet = wire.NewSet(
    DaoProviderSet,
    biz.NewUserBiz,
    service.NewUserService,
)
```

## 优势

1. **减少重复**：不需要在每个 `wire.Build` 中重复列出相同的 provider
2. **易于维护**：修改 provider 时只需更新一个地方
3. **清晰的结构**：代码组织更加清晰，易于理解
4. **灵活组合**：可以根据需要组合不同的 set

## 注意事项

- Set 可以包含其他 Set（嵌套）
- Set 可以包含单个 provider 函数
- 在 `wire.Build` 中可以混合使用 Set 和单个 provider
- Provider Set 是编译时确定的，不会影响运行时性能

