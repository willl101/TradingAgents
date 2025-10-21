# 任务分解 - {task_name}

> 创建时间: {timestamp}

## 任务总览

| 任务ID | 任务标题 | 预计工时 | 依赖关系 | 可并行 |
|--------|----------|----------|----------|--------|
| 1 | [任务标题] | 2-4h | 无 | ✅ |
| 2 | [任务标题] | 2-4h | 无 | ✅ |
| 3 | [任务标题] | 2-4h | Task 1 | ❌ |

---

## Task 1: [任务标题]

### 功能描述

[详细的业务逻辑和实现要求]

### 技术要求

- **语言/框架**: [技术栈]
- **核心库**: [使用的库]
- **数据库表**: [涉及的表]

### 输入契约

**依赖的接口**:
- `ModuleName.MethodName(param) -> ReturnType`

**依赖的数据结构**:
- `DataModel` 定义见 DESIGN.md

**前置条件**:
- 数据库表已创建
- 配置文件已准备

### 输出契约

**产生的文件**:
- `src/module/file.go`
- `src/module/file_test.go`

**产生的接口**:
- `ServiceName.MethodName(req RequestType) (ResponseType, error)`

**数据结构**:
```go
type RequestType struct {
    Field1 string `json:"field1"`
}

type ResponseType struct {
    Field1 string `json:"field1"`
    Field2 int    `json:"field2"`
}
```

### 验收标准

- [ ] 功能完整，符合需求描述
- [ ] 单元测试覆盖率 >= 80%
- [ ] 所有测试通过
- [ ] 代码符合团队规范
- [ ] 接口文档完整
- [ ] 错误处理完善

### 依赖关系

无依赖，可并行开发

### 验收状态

_（由 verifier 填写）_

### 验收遗留

_（由 verifier 填写）_

---

## Task 2: [任务标题]

### 功能描述
...

[重复 Task 1 的结构]

---

## 任务分解说明

### 并行机会识别

**可并行任务组**:
- Task 1, 2, 4: 独立模块，无依赖
- Task 3, 5: 依赖 Task 1，可在 Task 1 完成后并行

**有依赖任务链**:
- Task 1 → Task 3 → Task 6

### 任务粒度说明

每个任务预计 2-4 小时完成，包含:
- 需求理解
- 测试编写
- 功能实现
- 自我验证

---

**任务分解完成时间**: {timestamp}
**分解者**: Designer Agent
