# 冲突解决案例库

## 案例 1: 接口签名冲突

### 场景
Task 1 和 Task 2 都修改了同一个函数签名。

### 冲突代码
```go
<<<<<<< HEAD
func Login(username, password string) error
=======
func Login(req LoginRequest) (*LoginResponse, error)
>>>>>>> feature/user-auth-task2
```

### 解决步骤
1. 查看 DESIGN.md 中 Login 接口的定义
2. 如果设计文档明确定义使用 LoginRequest → 采用 Task 2
3. 如果设计文档未定义 → 选择更完整的实现（Task 2）
4. 记录决策到 MERGE_LOG.md

### 解决方案
```go
// 采用更完整的签名
func Login(req LoginRequest) (*LoginResponse, error)
```

### 决策记录
```markdown
### src/auth/login.go - Login 函数签名冲突
- **决策**: 采用 LoginRequest/LoginResponse 结构
- **理由**: 更易扩展，符合 RESTful API 设计
- **依据**: DESIGN.md 接口设计原则
```

## 案例 2: 数据结构字段冲突

### 场景
不同任务为同一个结构体添加了不同的字段。

### 冲突代码
```go
<<<<<<< HEAD
type User struct {
    ID   int
    Name string
}
=======
type User struct {
    ID    int
    Name  string
    Email string
}
>>>>>>> feature/user-auth-task3
```

### 解决步骤
1. 检查 DESIGN.md 中 User 模型定义
2. 合并所有字段（兼容性优先）
3. 确保字段不冲突

### 解决方案
```go
// 合并所有字段
type User struct {
    ID    int    `json:"id"`
    Name  string `json:"name"`
    Email string `json:"email"`
}
```

### 决策记录
```markdown
### src/models/user.go - User 结构体冲突
- **决策**: 合并所有字段
- **理由**: 兼容性优先，Email 字段不与现有字段冲突
- **依据**: DESIGN.md 数据模型定义
```

## 案例 3: 业务逻辑实现冲突

### 场景
不同任务对同一业务逻辑有不同实现。

### 冲突代码
```go
<<<<<<< HEAD
// Task 2: 使用 MD5 加密
hash := md5.Sum([]byte(password))
user.PasswordHash = hex.EncodeToString(hash[:])
=======
// Task 4: 使用 bcrypt 加密
hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
user.PasswordHash = string(hash)
>>>>>>> feature/user-auth-task4
```

### 解决步骤
1. 查看 DESIGN.md 安全要求
2. 选择更安全的方案（bcrypt）
3. 记录决策理由

### 解决方案
```go
// 采用更安全的 bcrypt
hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
if err != nil {
    return fmt.Errorf("failed to hash password: %w", err)
}
user.PasswordHash = string(hash)
```

### 决策记录
```markdown
### src/auth/password.go - 密码加密方法冲突
- **决策**: 使用 bcrypt
- **理由**: bcrypt 是行业标准，MD5 不安全
- **依据**: DESIGN.md 安全要求
```

## 案例 4: 导入语句冲突

### 场景
不同任务添加了不同的 import。

### 冲突代码
```go
<<<<<<< HEAD
import (
    "fmt"
    "github.com/pkg/errors"
)
=======
import (
    "fmt"
    "log"
)
>>>>>>> feature/user-auth-task3
```

### 解决步骤
1. 合并所有 import
2. 按字母顺序排序
3. 分组：标准库、第三方库、本地包

### 解决方案
```go
import (
    "fmt"
    "log"

    "github.com/pkg/errors"
)
```

## 案例 5: 配置文件冲突

### 场景
不同任务修改了同一个配置项。

### 冲突代码
```yaml
<<<<<<< HEAD
database:
  host: localhost
  port: 5432
=======
database:
  host: db.example.com
  port: 3306
>>>>>>> feature/config-task2
```

### 解决步骤
1. **停止自动合并**
2. 查看 CLARIFY.md 或 DESIGN.md 中的配置要求
3. 如果未明确定义 → 记录到 MERGE_WARNINGS.md
4. 建议人工检查

### 决策记录
```markdown
### config.yaml - 数据库配置冲突
- **冲突**: Task 1 使用 PostgreSQL (5432)，Task 2 使用 MySQL (3306)
- **当前采用**: Task 1 (PostgreSQL)
- **建议**: 请确认项目使用的数据库类型
```

## 案例 6: 函数内部逻辑冲突

### 场景
同一函数内部逻辑被不同任务修改。

### 冲突代码
```go
<<<<<<< HEAD
func CalculateDiscount(price float64) float64 {
    if price > 100 {
        return price * 0.9  // 10% 折扣
    }
    return price
}
=======
func CalculateDiscount(price float64) float64 {
    if price > 100 {
        return price * 0.85  // 15% 折扣
    }
    return price
}
>>>>>>> feature/discount-task4
```

### 解决步骤
1. 查看 CLARIFY.md 中的业务需求
2. 如果需求明确 → 采用正确的逻辑
3. 如果需求不明确 → 记录警告，建议人工检查

### 解决方案（需求明确 15% 折扣）
```go
func CalculateDiscount(price float64) float64 {
    if price > 100 {
        return price * 0.85  // 15% 折扣，符合需求
    }
    return price
}
```

### 决策记录
```markdown
### src/order/discount.go - 折扣计算逻辑冲突
- **决策**: 采用 15% 折扣
- **理由**: 符合 CLARIFY.md 中的业务需求
- **依据**: CLARIFY.md 功能需求第3条
```

## 案例 7: 测试文件冲突

### 场景
不同任务添加了不同的测试用例。

### 冲突代码
```go
<<<<<<< HEAD
func TestCreateUser(t *testing.T) {
    // Task 1 的测试
    user := &User{Name: "test1"}
    err := CreateUser(user)
    assert.NoError(t, err)
}
=======
func TestCreateUser(t *testing.T) {
    // Task 2 的测试
    user := &User{Name: "test2", Email: "test@example.com"}
    err := CreateUser(user)
    assert.NoError(t, err)
}
>>>>>>> feature/user-task2
```

### 解决步骤
1. 保留两个测试用例（更全面）
2. 重命名为不同的测试函数

### 解决方案
```go
func TestCreateUser_BasicInfo(t *testing.T) {
    user := &User{Name: "test1"}
    err := CreateUser(user)
    assert.NoError(t, err)
}

func TestCreateUser_WithEmail(t *testing.T) {
    user := &User{Name: "test2", Email: "test@example.com"}
    err := CreateUser(user)
    assert.NoError(t, err)
}
```

## 案例 8: README 文档冲突

### 场景
不同任务更新了 README 的不同部分。

### 冲突代码
```markdown
<<<<<<< HEAD
## 功能特性
- 用户注册
- 用户登录
=======
## 功能特性
- 用户管理
- 权限控制
>>>>>>> feature/auth-task3
```

### 解决步骤
1. 合并所有功能点
2. 去重
3. 按逻辑顺序排列

### 解决方案
```markdown
## 功能特性
- 用户注册
- 用户登录
- 用户管理
- 权限控制
```

## 冲突解决决策树

```
发现冲突
    ├─ 配置文件/数据库迁移 → 记录警告，建议人工检查
    ├─ 接口签名 → 查看 DESIGN.md → 采用设计文档定义
    ├─ 数据结构 → 合并所有字段（兼容性优先）
    ├─ 业务逻辑 → 查看 CLARIFY.md → 采用符合需求的实现
    ├─ 测试代码 → 保留所有测试（重命名避免冲突）
    ├─ 文档 → 合并内容，去重
    └─ 其他 → 分析上下文，基于设计原则决策
```

## 冲突标记说明

```
<<<<<<< HEAD
当前分支的代码
=======
待合并分支的代码
>>>>>>> feature/branch-name
```

## 自动解决 vs 人工介入

### 可自动解决
- ✅ 不同文件的修改
- ✅ 同一文件不同位置的修改
- ✅ 纯新增的字段/函数
- ✅ 可合并的 import

### 需人工介入
- ⚠️  配置文件冲突
- ⚠️  数据库迁移文件冲突
- ⚠️  API 路由定义冲突
- ⚠️  核心业务逻辑冲突（需求不明确）
- ⚠️  大规模冲突（超过 10 处）
