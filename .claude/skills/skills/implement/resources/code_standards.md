# 代码质量标准详细规范

## 命名规范

### 变量命名
- **驼峰命名**: `userName`, `userId`, `orderCount`
- **见名知意**: 避免 `a`, `b`, `temp` 等无意义命名
- **布尔变量**: 使用 `is`, `has`, `can` 等前缀
  - ✅ `isActive`, `hasPermission`, `canEdit`
  - ❌ `active`, `permission`, `edit`

### 函数命名
- **动词开头**: `getUser`, `saveOrder`, `validateInput`
- **清晰表达行为**:
  - ✅ `calculateTotalPrice()`
  - ❌ `calc()` 或 `process()`
- **一致性**: 同类操作使用相同动词
  - CRUD: `create`, `read`/`get`, `update`, `delete`

### 常量命名
- **大写下划线分隔**: `MAX_RETRY_COUNT`, `DEFAULT_TIMEOUT`
- **枚举**:
  - Go: `const ( StatusActive = "active" )`
  - Java: `public static final String STATUS_ACTIVE = "active";`

### 类型/类命名
- **首字母大写** (Go, Java, Python class)
- **名词**: `User`, `OrderService`, `PaymentProcessor`
- **避免冗余**:
  - ✅ `user.Name`
  - ❌ `user.UserName` (当 user 已经表明是用户)

## 代码风格

### 缩进和空格
- **统一缩进**: 4空格或1个tab（项目内保持一致）
- **空行分隔逻辑块**: 不同功能之间加空行
```go
// 好的例子
func ProcessOrder(order *Order) error {
    // 验证订单
    if err := validateOrder(order); err != nil {
        return err
    }

    // 计算价格
    total := calculateTotal(order)

    // 保存订单
    return saveOrder(order, total)
}
```

### 行长度
- **最大 120 字符**: 超过则换行
- **换行时保持缩进**: 对齐参数或使用双倍缩进

### 嵌套深度
- **最多 3 层**: 超过说明逻辑复杂，需要重构
- **提前返回**: 减少嵌套
```go
// 不好的例子
func Process(data string) error {
    if data != "" {
        if valid := validate(data); valid {
            if result := process(data); result != nil {
                return save(result)
            }
        }
    }
    return nil
}

// 好的例子
func Process(data string) error {
    if data == "" {
        return nil
    }

    if !validate(data) {
        return errors.New("invalid data")
    }

    result := process(data)
    if result == nil {
        return errors.New("process failed")
    }

    return save(result)
}
```

## 函数设计

### 函数长度
- **原则**: ≤ 50 行
- **理由**: 超过 50 行说明职责不单一
- **拆分策略**: 提取子函数

### 参数数量
- **最多 5 个参数**: 超过使用结构体封装
```go
// 不好
func CreateUser(name, email, phone, address, city, country string) error

// 好
type UserInfo struct {
    Name    string
    Email   string
    Phone   string
    Address string
    City    string
    Country string
}

func CreateUser(info UserInfo) error
```

### 单一职责
- 一个函数只做一件事
- 函数名应该清晰表达这件事

### 圈复杂度
- **最大值**: ≤ 10
- **计算**: if/for/while/case 每个分支 +1
- **降低方法**: 提取条件判断为函数

## 注释规范

### 何时需要注释
- ✅ 复杂业务逻辑
- ✅ 非直观的算法
- ✅ 重要的设计决策
- ✅ 公开的 API 接口
- ❌ 显而易见的代码（如 `i++` // 增加i）

### 注释格式

**Go**:
```go
// GetUserByID 根据ID获取用户信息
// 参数:
//   id - 用户ID
// 返回:
//   *User - 用户对象
//   error - 错误信息
func GetUserByID(id int64) (*User, error) {
    // 从缓存查询
    if user := cache.Get(id); user != nil {
        return user, nil
    }

    // 从数据库查询
    return db.QueryUser(id)
}
```

**Java**:
```java
/**
 * 根据ID获取用户信息
 *
 * @param id 用户ID
 * @return 用户对象
 * @throws UserNotFoundException 用户不存在
 */
public User getUserById(Long id) throws UserNotFoundException {
    // 实现代码
}
```

## 错误处理

### Go 错误处理
```go
// 1. 基本错误处理
if err != nil {
    return fmt.Errorf("failed to process: %w", err)
}

// 2. 自定义错误类型
type ValidationError struct {
    Field   string
    Message string
}

func (e *ValidationError) Error() string {
    return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

// 3. 错误包装
if err := doSomething(); err != nil {
    return fmt.Errorf("operation failed: %w", err)
}
```

### JavaScript 错误处理
```javascript
// 1. try-catch
try {
    await operation()
} catch (error) {
    throw new Error(`Operation failed: ${error.message}`)
}

// 2. 自定义错误类
class ValidationError extends Error {
    constructor(field, message) {
        super(message)
        this.field = field
        this.name = 'ValidationError'
    }
}

// 3. Promise 错误处理
operation()
    .catch(error => {
        console.error('Operation failed:', error)
        throw error
    })
```

### Python 错误处理
```python
# 1. try-except
try:
    operation()
except ValueError as e:
    raise ValueError(f"Operation failed: {e}")

# 2. 自定义异常
class ValidationError(Exception):
    def __init__(self, field, message):
        self.field = field
        self.message = message
        super().__init__(f"{field}: {message}")

# 3. 上下文管理器
with open('file.txt') as f:
    data = f.read()  # 自动关闭文件
```

## 数据库操作规范

### SQL 注入防护
```go
// ❌ 不安全 - SQL 注入风险
query := fmt.Sprintf("SELECT * FROM users WHERE name = '%s'", userName)

// ✅ 安全 - 参数化查询
query := "SELECT * FROM users WHERE name = ?"
db.Query(query, userName)
```

### 连接管理
```go
// 使用连接池
db, err := sql.Open("mysql", dsn)
db.SetMaxOpenConns(25)
db.SetMaxIdleConns(5)

// 及时释放连接
rows, err := db.Query(query)
if err != nil {
    return err
}
defer rows.Close()  // 确保关闭
```

### N+1 查询避免
```go
// ❌ N+1 查询
users := getUsers()  // 1 次查询
for _, user := range users {
    orders := getOrdersByUserID(user.ID)  // N 次查询
}

// ✅ JOIN 或 IN 查询
users := getUsers()
userIDs := extractIDs(users)
orders := getOrdersByUserIDs(userIDs)  // 1 次查询
```

### 事务处理
```go
tx, err := db.Begin()
if err != nil {
    return err
}
defer tx.Rollback()  // 确保失败时回滚

// 执行多个操作
if err := tx.Exec(query1); err != nil {
    return err
}
if err := tx.Exec(query2); err != nil {
    return err
}

// 提交事务
return tx.Commit()
```

## API 设计规范

### RESTful 风格
- **GET**: 查询资源（幂等）
- **POST**: 创建资源（非幂等）
- **PUT**: 更新资源（幂等）
- **PATCH**: 部分更新（非幂等）
- **DELETE**: 删除资源（幂等）

### URL 设计
```
GET    /api/v1/users          # 获取用户列表
GET    /api/v1/users/:id      # 获取单个用户
POST   /api/v1/users          # 创建用户
PUT    /api/v1/users/:id      # 更新用户
DELETE /api/v1/users/:id      # 删除用户

GET    /api/v1/users/:id/orders  # 获取用户的订单
```

### HTTP 状态码
- `200 OK`: 成功
- `201 Created`: 创建成功
- `204 No Content`: 成功但无内容
- `400 Bad Request`: 请求参数错误
- `401 Unauthorized`: 未认证
- `403 Forbidden`: 无权限
- `404 Not Found`: 资源不存在
- `500 Internal Server Error`: 服务器错误

### 统一响应格式
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "id": 1,
    "name": "用户名"
  }
}

// 错误响应
{
  "code": 40001,
  "message": "参数错误: email 格式不正确",
  "data": null
}
```

## 测试代码规范

### 测试命名
- **格式**: `Test<FunctionName>_<Scenario>_<ExpectedResult>`
- **示例**:
  - `TestCreateUser_ValidInput_Success`
  - `TestCreateUser_DuplicateEmail_Error`

### 测试结构 (AAA 模式)
```go
func TestCreateUser_ValidInput_Success(t *testing.T) {
    // Arrange - 准备测试数据
    user := &User{
        Name:  "test",
        Email: "test@example.com",
    }

    // Act - 执行测试
    err := CreateUser(user)

    // Assert - 验证结果
    assert.NoError(t, err)
    assert.NotZero(t, user.ID)
}
```

### 表驱动测试
```go
func TestValidateEmail(t *testing.T) {
    tests := []struct {
        name    string
        email   string
        wantErr bool
    }{
        {"valid email", "test@example.com", false},
        {"missing @", "testexample.com", true},
        {"empty", "", true},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := ValidateEmail(tt.email)
            if (err != nil) != tt.wantErr {
                t.Errorf("ValidateEmail() error = %v, wantErr %v", err, tt.wantErr)
            }
        })
    }
}
```

## 性能优化建议

### 字符串拼接
```go
// ❌ 慢 - 频繁创建新字符串
var result string
for _, s := range strings {
    result += s
}

// ✅ 快 - 使用 strings.Builder
var builder strings.Builder
for _, s := range strings {
    builder.WriteString(s)
}
result := builder.String()
```

### 切片预分配
```go
// ❌ 可能多次扩容
var users []User
for _, id := range ids {
    users = append(users, getUser(id))
}

// ✅ 预分配容量
users := make([]User, 0, len(ids))
for _, id := range ids {
    users = append(users, getUser(id))
}
```

### 缓存计算结果
```go
// ❌ 重复计算
for i := 0; i < len(arr); i++ {
    if i < len(arr) - 1 {  // len(arr) 每次都计算
        // ...
    }
}

// ✅ 缓存长度
n := len(arr)
for i := 0; i < n; i++ {
    if i < n - 1 {
        // ...
    }
}
```

## 安全规范

### 敏感信息
- ❌ 不要硬编码密码、密钥、Token
- ✅ 使用环境变量或配置文件（不提交到 git）

### 密码处理
```go
// ❌ 明文存储
user.Password = password

// ✅ 加密存储
hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
user.PasswordHash = string(hash)

// 验证
bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
```

### 输入验证
```go
// 始终验证用户输入
func CreateUser(req *CreateUserRequest) error {
    if err := validateEmail(req.Email); err != nil {
        return fmt.Errorf("invalid email: %w", err)
    }

    if len(req.Password) < 8 {
        return errors.New("password too short")
    }

    // ...
}
```
