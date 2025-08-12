# 数据库仓储接口使用指南

## 概述

本包提供了完整的数据库操作接口，采用仓储模式（Repository Pattern）设计，为其他模块提供简洁、易用的数据库操作方法。

## 核心特性

- **仓储模式**：每个数据模型都有对应的仓储接口
- **事务支持**：提供事务执行方法，确保数据一致性
- **业务逻辑封装**：内置常用的业务逻辑方法
- **类型安全**：使用Go的类型系统确保数据安全
- **错误处理**：统一的错误处理机制

## 仓储接口列表

### 1. UserRepository - 用户数据仓储

```go
// 全局实例
Users := &UserRepository{}

// 常用方法
Users.CreateUser(user *models.User) error
Users.GetUserByID(id uint) (*models.User, error)
Users.GetUserByUsername(username string) (*models.User, error)
Users.GetUserByEmail(email string) (*models.User, error)
Users.UpdateUser(user *models.User) error
Users.UpdateUserGenerationCount(userID uint, count int) error
Users.ResetUserDailyGenerationCount(userID uint, count int) error
Users.GetAllUsers() ([]models.User, error)
Users.DeleteUser(id uint) error
```

### 2. AI3DModelRepository - AI3D模型数据仓储

```go
// 全局实例
AI3DModels := &AI3DModelRepository{}

// 常用方法
AI3DModels.CreateAI3DModel(model *models.AI3DModel) error
AI3DModels.GetAI3DModelByID(id uint) (*models.AI3DModel, error)
AI3DModels.GetAI3DModelsByUserID(userID uint) ([]models.AI3DModel, error)
AI3DModels.GetAI3DModelsByStatus(status string) ([]models.AI3DModel, error)
AI3DModels.GetPublicAI3DModels(limit int) ([]models.AI3DModel, error)
AI3DModels.SearchAI3DModels(query, category string, limit int) ([]models.AI3DModel, error)
AI3DModels.UpdateAI3DModel(model *models.AI3DModel) error
AI3DModels.UpdateAI3DModelStatus(id uint, status string) error
AI3DModels.DeleteAI3DModel(id uint) error
```

### 3. AI3DGenerationLogRepository - AI3D生成日志数据仓储

```go
// 全局实例
AI3DGenerationLogs := &AI3DGenerationLogRepository{}

// 常用方法
AI3DGenerationLogs.CreateAI3DGenerationLog(log *models.AI3DGenerationLog) error
AI3DGenerationLogs.GetAI3DGenerationLogsByModelID(modelID uint) ([]models.AI3DGenerationLog, error)
AI3DGenerationLogs.UpdateAI3DGenerationLog(log *models.AI3DGenerationLog) error
```

### 4. CollectionRepository - 收藏数据仓储

```go
// 全局实例
Collections := &CollectionRepository{}

// 常用方法
Collections.CreateCollection(collection *models.Collection) error
Collections.GetCollectionsByUserID(userID uint) ([]models.Collection, error
Collections.CheckCollectionExists(userID uint, itemType, itemID string) (bool, error)
Collections.DeleteCollection(userID uint, itemType, itemID string) error
```

### 5. UserFollowRepository - 用户关注数据仓储

```go
// 全局实例
UserFollows := &UserFollowRepository{}

// 常用方法
UserFollows.CreateUserFollow(follow *models.UserFollow) error
UserFollows.CheckFollowExists(followerID, followingID uint) (bool, error)
UserFollows.GetFollowers(userID uint) ([]models.User, error)
UserFollows.GetFollowing(userID uint) ([]models.User, error)
UserFollows.DeleteUserFollow(followerID, followingID uint) error
```

### 6. LogRepository - 系统日志数据仓储

```go
// 全局实例
Logs := &LogRepository{}

// 常用方法
Logs.CreateLog(log *models.Log) error
Logs.GetLogsByUserID(userID uint, limit int) ([]models.Log, error)
Logs.GetLogsByAction(action string, limit int) ([]models.Log, error)
```

## 业务逻辑方法

### 用户相关

```go
// 获取用户完整统计信息
GetUserWithStats(userID uint) (*models.User, error)

// 检查用户生成次数限制
CheckUserGenerationLimit(userID uint) (bool, int, error)

// 减少用户生成次数
DecreaseUserGenerationCount(userID uint) error
```

### 事务支持

```go
// 执行事务
Transaction(func(tx *gorm.DB) error) error
```

## 使用示例

### 基本CRUD操作

```go
package main

import (
    "log"
    "word_go_plus_server/internal/db"
    "word_go_plus_server/internal/models"
)

func main() {
    // 初始化数据库
    db.InitDB()
    
    // 创建用户
    user := &models.User{
        Username: "testuser",
        Password: "hashedpassword",
        Email:    "test@example.com",
        Role:     "user",
    }
    
    err := db.Users.CreateUser(user)
    if err != nil {
        log.Fatal("创建用户失败:", err)
    }
    
    // 查找用户
    foundUser, err := db.Users.GetUserByUsername("testuser")
    if err != nil {
        log.Fatal("查找用户失败:", err)
    }
    
    log.Printf("找到用户: %s", foundUser.Username)
}
```

### 复杂查询操作

```go
// 搜索AI3D模型
models, err := db.AI3DModels.SearchAI3DModels("猫", "动物", 10)
if err != nil {
    log.Fatal("搜索失败:", err)
}

for _, model := range models {
    log.Printf("模型: %s, 分类: %s", model.Title, model.Category)
}
```

### 事务操作

```go
err := db.Transaction(func(tx *gorm.DB) error {
    // 创建模型
    model := &models.AI3DModel{...}
    if err := tx.Create(model).Error; err != nil {
        return err
    }
    
    // 创建日志
    log := &models.AI3DGenerationLog{...}
    if err := tx.Create(log).Error; err != nil {
        return err
    }
    
    // 减少用户次数
    if err := tx.Model(&models.User{}).
        Where("id = ?", userID).
        Update("daily_generation_count", gorm.Expr("daily_generation_count - 1")).
        Error; err != nil {
        return err
    }
    
    return nil
})

if err != nil {
    log.Fatal("事务执行失败:", err)
}
```

### 业务逻辑使用

```go
// 检查用户是否可以生成模型
canGenerate, remainingCount, err := db.CheckUserGenerationLimit(userID)
if err != nil {
    log.Fatal("检查失败:", err)
}

if canGenerate {
    if remainingCount == -1 {
        log.Println("用户无限制")
    } else {
        log.Printf("剩余次数: %d", remainingCount)
    }
    
    // 减少次数
    err = db.DecreaseUserGenerationCount(userID)
    if err != nil {
        log.Fatal("减少次数失败:", err)
    }
} else {
    log.Printf("次数不足，剩余: %d", remainingCount)
}
```

## 最佳实践

### 1. 错误处理

```go
user, err := db.Users.GetUserByID(userID)
if err != nil {
    // 根据错误类型进行不同处理
    if errors.Is(err, gorm.ErrRecordNotFound) {
        return "用户不存在"
    }
    return "系统错误"
}
```

### 2. 事务使用

```go
// 涉及多个数据操作时，使用事务
err := db.Transaction(func(tx *gorm.DB) error {
    // 所有操作都在事务中
    return nil
})
```

### 3. 批量操作

```go
// 对于大量数据，考虑分批处理
users, err := db.Users.GetAllUsers()
if err != nil {
    return err
}

for i := 0; i < len(users); i += 100 {
    end := i + 100
    if end > len(users) {
        end = len(users)
    }
    
    batch := users[i:end]
    // 处理这一批数据
}
```

## 注意事项

1. **初始化顺序**：使用仓储接口前必须先调用 `db.InitDB()`
2. **错误处理**：所有方法都返回错误，必须进行错误检查
3. **事务边界**：事务函数中的操作要尽可能简单，避免长时间占用连接
4. **并发安全**：仓储接口是线程安全的，可以并发使用
5. **资源管理**：数据库连接由包内部管理，无需手动关闭

## 扩展指南

如需添加新的仓储接口：

1. 在 `repository.go` 中定义新的仓储结构体
2. 实现必要的CRUD方法
3. 在全局实例中添加新实例
4. 在 `examples.go` 中添加使用示例
5. 更新本README文档

## 性能优化建议

1. **索引优化**：确保常用查询字段有适当的数据库索引
2. **查询优化**：使用 `Select` 只查询需要的字段
3. **分页查询**：对于大量数据使用 `Limit` 和 `Offset`
4. **缓存策略**：对于频繁查询的数据考虑添加缓存层
5. **连接池**：合理配置数据库连接池参数
