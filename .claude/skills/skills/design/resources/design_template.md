# 架构设计文档 - {task_name}

> 创建时间: {timestamp}

## 项目概述

[基于 CLARIFY.md 的需求概述]

## 整体架构

```mermaid
graph TB
    A[客户端] --> B[API网关]
    B --> C[业务逻辑层]
    C --> D[数据访问层]
    D --> E[数据库]
```

[使用 mermaid 图表描述系统整体架构]

## 核心组件

### 组件1: [组件名称]
- **职责**: [组件的核心职责]
- **输入**: [输入数据/接口]
- **输出**: [输出数据/接口]
- **依赖**: [依赖的其他组件]

### 组件2: [组件名称]
- ...

## 模块划分

```
项目根目录/
├── [模块1]/           # 模块描述
│   ├── [子模块]
│   └── [子模块]
├── [模块2]/           # 模块描述
└── [模块3]/           # 模块描述
```

## API 接口契约

### 接口1: [接口名称]

**请求**:
```
Method: POST
Path: /api/v1/xxx
Headers:
  Content-Type: application/json
  Authorization: Bearer {token}

Body:
{
  "field1": "value",
  "field2": 123
}
```

**响应**:
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "id": 1,
    "result": "xxx"
  }
}
```

## 数据结构定义

### 数据模型1: [模型名称]

```go
type ModelName struct {
    ID        int64     `json:"id" db:"id"`
    Name      string    `json:"name" db:"name"`
    CreatedAt time.Time `json:"created_at" db:"created_at"`
}
```

**字段说明**:
- `id`: 主键
- `name`: 名称，必填
- `created_at`: 创建时间

## 技术选型

### 后端技术栈
- **语言**: [Go/Java/Python]
- **框架**: [Gin/Spring Boot/Django]
- **数据库**: [PostgreSQL/MySQL]
- **缓存**: [Redis]

### 前端技术栈
- **框架**: [React/Vue]
- **状态管理**: [Redux/Vuex]

### 基础设施
- **容器化**: Docker
- **编排**: Kubernetes (可选)
- **CI/CD**: GitHub Actions

## 关键设计决策

### 决策1: [决策主题]
- **问题**: [遇到的问题或选择]
- **决策**: [最终决定]
- **理由**: [决策理由]
- **替代方案**: [其他考虑过的方案]

### 决策2: [决策主题]
- ...

## 非功能性需求

### 性能要求
- API 响应时间 < 200ms
- 支持并发: 1000 QPS

### 安全要求
- 所有 API 需要认证
- 密码使用 bcrypt 加密
- SQL 使用参数化查询

### 可维护性
- 代码测试覆盖率 >= 80%
- 关键逻辑有完整注释
- 遵循团队代码规范

## 部署架构

```mermaid
graph LR
    A[负载均衡] --> B[应用服务器1]
    A --> C[应用服务器2]
    B --> D[数据库主]
    C --> D
    D --> E[数据库从]
```

## 风险和挑战

### 风险1: [风险描述]
- **影响**: [潜在影响]
- **缓解措施**: [应对方案]

### 风险2: [风险描述]
- ...

## 后续扩展规划

- [ ] 功能扩展点1
- [ ] 功能扩展点2
- [ ] 性能优化方向

---

**设计完成时间**: {timestamp}
**设计者**: Designer Agent
