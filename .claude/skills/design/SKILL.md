---
name: design
description: System architecture design and task decomposition strategy - creates DESIGN.md and TASK.md with clear API contracts and parallel development opportunities
---

# 架构设计与任务分解 Skill

## 概述

基于需求澄清文档进行架构设计和任务分解，最大化并行开发机会，确保任务粒度适中、接口契约清晰。

**核心能力**:
- 模块化架构设计
- 智能任务分解（识别并行机会）
- 清晰的接口契约定义
- 自动生成设计文档和任务列表

## 快速使用

### 初始化设计文档
```bash
bash .claude/skills/design/scripts/init_design_docs.sh <task_name>
```

生成文件:
- `.claude/docs/{task_name}/DESIGN.md` - 架构设计
- `.claude/docs/{task_name}/TASK.md` - 任务分解

### 设计流程

```
需求分解 → 模块划分 → 接口设计 → 技术选型 → 任务分解
```

## 第一部分: 架构设计

### 设计原则

1. **模块化**: 按业务边界划分，高内聚低耦合
2. **接口契约**: 明确的输入输出定义
3. **依赖最小化**: 避免循环依赖
4. **可测试性**: 每个模块可独立测试

### 设计流程

<details>
<summary>第一步: 需求分解</summary>

基于 CLARIFY.md:
1. 识别核心业务实体（如用户、订单、商品）
2. 提取业务流程（如注册流程、下单流程）
3. 确定系统边界（哪些是系统内部，哪些是外部依赖）

</details>

<details>
<summary>第二步: 模块划分</summary>

1. **参考当前模块划分以及按业务领域分层**:

2. **确定模块依赖关系**:
   - 使用依赖倒置原则
   - 避免循环依赖

3. **绘制架构图**:
   - 使用 mermaid 语法
   - 清晰展示模块间关系

</details>

<details>
<summary>第三步: 接口设计</summary>

1. **定义模块间接口**:
   - 服务接口: `ServiceName.MethodName(params) -> result`
   - API 接口: RESTful 风格

2. **设计数据结构**:
   - 请求/响应模型
   - 数据库模型
   - DTO 转换

3. **确定 API 契约**:
   - HTTP Method、Path、Headers
   - 请求/响应格式
   - 错误码规范

</details>

<details>
<summary>第四步: 技术选型</summary>

基于以下因素决策:
- 业务需求特性
- 团队技术能力
- 维护成本
- 社区生态

记录关键决策和理由到 DESIGN.md

</details>

### DESIGN.md 必须包含

- ✅ 整体架构图 (mermaid)
- ✅ 核心组件和职责
- ✅ API 接口契约
- ✅ 数据结构定义
- ✅ 技术选型说明
- ✅ 关键设计决策

**模板**: `resources/design_template.md`

## 第二部分: 任务分解

### 分解原则

1. **独立性优先**: 最大化并行机会，最小化依赖
2. **粒度适中**: 单个任务 2-4 小时完成
3. **可验证性**: 明确的验收标准
4. **清晰契约**: 明确输入依赖和输出产物

### 分解策略

**按模块边界分解**:
```
用户认证系统
├── Task 1: 用户注册模块（独立，可并行）
├── Task 2: 用户登录模块（独立，可并行）
├── Task 3: Token 管理模块（依赖 Task 2）
└── Task 4: 权限验证模块（独立，可并行）
```

**按技术层次分解**:
```
完整功能
├── Task 1: 数据库 Schema + DAO（基础，优先）
├── Task 2: Service 业务逻辑（依赖 Task 1）
├── Task 3: API 接口层（依赖 Task 2）
└── Task 4: 单元测试（可与 2、3 并行）
```

### 识别并行机会

**可并行任务** (无依赖):
- ✅ 不同业务模块
- ✅ 接口已定义的不同层
- ✅ 独立的工具和服务

**有依赖任务**:
- ❌ 数据层 → 逻辑层 → 接口层
- ❌ 基础设施 → 业务功能
- ❌ 接口定义 → 接口实现

### 任务质量自查

生成 TASK.md 后检查:
- [ ] 任务标题格式正确: `## Task <数字>: 描述`
- [ ] 任务编号连续 (1, 2, 3...)
- [ ] 每个任务都有完整章节
- [ ] 输入输出契约明确
- [ ] 验收标准可验证
- [ ] 依赖关系清晰
- [ ] 最大化了并行机会

## 资源文件

- **DESIGN 模板**: `resources/design_template.md`
- **TASK 模板**: `resources/task_template.md`
- **初始化脚本**: `scripts/init_design_docs.sh`

## 输出产物

1. **DESIGN.md**: 完整的架构设计文档
   - 架构图、组件说明
   - 接口契约、数据结构
   - 技术选型、设计决策

2. **TASK.md**: 详细的任务分解列表
   - 每个任务的完整定义
   - 清晰的依赖关系
   - 并行机会标识
