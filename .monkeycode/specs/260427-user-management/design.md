# 用户管理功能技术设计方案

需求名称：260427-user-management
更新日期：2026-04-27

## 1. 概述

### 1.1 项目背景

MonkeyCode 是一个前后端分离的开发平台，后端采用 Go + ent ORM + Echo 框架，前端采用 React + Vite + TypeScript。当前系统已具备基础的用户领域模型和部分功能，但缺乏完整的用户管理体系。

### 1.2 需求范围

本次设计涵盖以下用户管理功能：

| 功能模块 | 说明 |
|---------|------|
| 管理员后台用户管理 | 管理员对用户账号的增删改查、禁用/启用、角色分配 |
| 用户个人资料管理 | 用户修改个人信息、头像、邮箱等 |
| 用户认证与授权 | 用户登录、注册、JWT 令牌管理 |
| 用户角色权限管理 | 角色定义、权限分配、访问控制（RBAC） |

### 1.4 技术决策

- 数据库：PostgreSQL（单租户）
- OAuth：暂不支持
- 超级管理员：初始化账号为 `admin` / `123456`

### 1.3 约束条件

- 后端技术栈：Go 1.25 + ent 0.14.5 + Echo v4
- 前端技术栈：React 19 + TypeScript + Vite
- 数据库：PostgreSQL
- 缓存：Redis
- 认证方式：JWT

---

## 2. 架构设计

### 2.1 系统架构图

```mermaid
graph TD
    subgraph Frontend["前端 React"]
        UI[用户管理界面]
        API[API Client]
    end

    subgraph Backend["后端 Go Echo"]
        Handler[Handler 层]
        Usecase[Usecase 层]
        Repo[Repo 层]
        Domain[Domain 层]
    end

    subgraph Infrastructure["基础设施"]
        DB[(PostgreSQL)]
        Redis[(Redis)]
    end

    UI --> API
    API --> Handler
    Handler --> Usecase
    Usecase --> Repo
    Usecase --> Domain
    Repo --> DB
    Repo --> Redis
```

### 2.2 分层职责

| 层次 | 职责 | 代码位置 |
|------|------|---------|
| Handler | HTTP 请求处理、参数校验、响应封装 | `biz/user/handler/` |
| Usecase | 业务逻辑编排、事务管理 | `biz/user/usecase/` |
| Repo | 数据访问层、CRUD 操作 | `biz/user/repo/` |
| Domain | 领域模型、业务规则定义 | `domain/user.go` |

### 2.3 模块结构

```
backend/biz/user/
├── handler/
│   └── v1/
│       ├── user.go          # 用户管理 API
│       ├── auth.go          # 认证授权 API
│       └── role.go          # 角色权限 API
├── usecase/
│   ├── user.go              # 用户用例
│   ├── auth.go              # 认证用例
│   └── role.go              # 角色用例
├── repo/
│   ├── user.go              # 用户仓储
│   └── role.go              # 角色仓储
└── register.go              # 依赖注入注册
```

---

## 3. 数据模型

### 3.1 现有实体扩展

#### User 实体（已存在）

| 字段 | 类型 | 说明 |
|------|------|------|
| id | uuid.UUID | 主键 |
| name | string | 用户名 |
| email | string | 邮箱 |
| avatar_url | string | 头像 URL |
| password | string | 密码（加密存储） |
| role | UserRole | 角色 |
| status | UserStatus | 状态 |
| is_blocked | bool | 是否被禁用 |
| default_configs | map | 默认配置 |
| created_at | time.Time | 创建时间 |
| updated_at | time.Time | 更新时间 |

### 3.2 新增实体

#### Role 实体

| 字段 | 类型 | 说明 |
|------|------|------|
| id | uuid.UUID | 主键 |
| name | string | 角色名（如：admin, user, viewer） |
| description | string | 角色描述 |
| permissions | []string | 权限列表 |
| created_at | time.Time | 创建时间 |
| updated_at | time.Time | 更新时间 |

#### UserRoleBinding 实体

| 字段 | 类型 | 说明 |
|------|------|------|
| id | uuid.UUID | 主键 |
| user_id | uuid.UUID | 用户 ID |
| role_id | uuid.UUID | 角色 ID |
| created_at | time.Time | 创建时间 |

### 3.3 ent Schema 设计

#### role.go

```go
func (Role) Fields() []ent.Field {
    return []ent.Field{
        field.UUID("id", uuid.UUID{}).Unique(),
        field.String("name").NotEmpty().Unique(),
        field.String("description").Optional(),
        field.Strings("permissions"),
        field.Time("created_at").Default(time.Now),
        field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
    }
}

func (Role) Edges() []ent.Edge {
    return []ent.Edge{
        edge.To("user_bindings", UserRoleBinding.Type),
    }
}
```

#### user_role_binding.go

```go
func (UserRoleBinding) Fields() []ent.Field {
    return []ent.Field{
        field.UUID("id", uuid.UUID{}).Unique(),
        field.UUID("user_id"),
        field.UUID("role_id"),
        field.Time("created_at").Default(time.Now),
    }
}

func (UserRoleBinding) Edges() []ent.Edge {
    return []ent.Edge{
        edge.From("user", User.Type).Field("user_id").Ref("role_bindings").Unique(),
        edge.From("role", Role.Type).Field("role_id").Ref("user_bindings"),
    }
}
```

---

## 4. API 接口设计

### 4.1 用户管理 API

#### 4.1.1 获取用户列表

```
GET /api/v1/admin/users
```

**请求参数：**

| 参数 | 类型 | 位置 | 说明 |
|------|------|------|------|
| page | int | query | 页码，默认 1 |
| page_size | int | query | 每页数量，默认 20 |
| keyword | string | query | 搜索关键词（用户名/邮箱） |
| status | string | query | 用户状态筛选 |

**响应：**

```json
{
    "code": 0,
    "message": "success",
    "data": {
        "users": [
            {
                "id": "uuid",
                "name": "string",
                "email": "string",
                "avatar_url": "string",
                "role": "admin",
                "status": "active",
                "is_blocked": false,
                "created_at": "2026-04-27T10:00:00Z"
            }
        ],
        "total": 100,
        "page": 1,
        "page_size": 20
    }
}
```

#### 4.1.2 获取用户详情

```
GET /api/v1/admin/users/:id
```

**响应：**

```json
{
    "code": 0,
    "message": "success",
    "data": {
        "id": "uuid",
        "name": "string",
        "email": "string",
        "avatar_url": "string",
        "role": "admin",
        "status": "active",
        "is_blocked": false,
        "roles": ["admin", "developer"],
        "created_at": "2026-04-27T10:00:00Z",
        "updated_at": "2026-04-27T10:00:00Z"
    }
}
```

#### 4.1.3 创建用户

```
POST /api/v1/admin/users
```

**请求体：**

```json
{
    "name": "string",
    "email": "string",
    "password": "string",
    "role": "user"
}
```

#### 4.1.4 更新用户

```
PUT /api/v1/admin/users/:id
```

**请求体：**

```json
{
    "name": "string",
    "email": "string",
    "avatar_url": "string",
    "role": "admin"
}
```

#### 4.1.5 删除用户（软删除）

```
DELETE /api/v1/admin/users/:id
```

#### 4.1.6 禁用/启用用户

```
POST /api/v1/admin/users/:id/block
POST /api/v1/admin/users/:id/unblock
```

#### 4.1.7 重置用户密码

```
POST /api/v1/admin/users/:id/reset-password
```

---

### 4.2 个人资料管理 API

#### 4.2.1 获取个人资料

```
GET /api/v1/user/profile
```

#### 4.2.2 更新个人资料

```
PUT /api/v1/user/profile
```

**请求体：**

```json
{
    "name": "string",
    "avatar_url": "string"
}
```

#### 4.2.3 修改密码

```
PUT /api/v1/user/password
```

**请求体：**

```json
{
    "old_password": "string",
    "new_password": "string"
}
```

#### 4.2.4 绑定邮箱

```
POST /api/v1/user/email/bind
```

**请求体：**

```json
{
    "email": "string",
    "captcha_token": "string"
}
```

---

### 4.3 认证授权 API

#### 4.3.1 用户登录

```
POST /api/v1/auth/login
```

**请求体：**

```json
{
    "email": "string",
    "password": "string"
}
```

#### 4.3.2 用户注册

```
POST /api/v1/auth/register
```

**请求体：**

```json
{
    "name": "string",
    "email": "string",
    "password": "string"
}
```

#### 4.3.3 登出

```
POST /api/v1/auth/logout
```

#### 4.3.4 刷新令牌

```
POST /api/v1/auth/refresh
```

---

### 4.4 角色权限 API

#### 4.4.1 获取角色列表

```
GET /api/v1/admin/roles
```

#### 4.4.2 创建角色

```
POST /api/v1/admin/roles
```

**请求体：**

```json
{
    "name": "string",
    "description": "string",
    "permissions": ["user:read", "user:write", "user:delete"]
}
```

#### 4.4.3 分配角色

```
POST /api/v1/admin/users/:id/roles
```

**请求体：**

```json
{
    "role_ids": ["uuid1", "uuid2"]
}
```

---

## 5. 权限设计

### 5.1 预定义角色

| 角色 | 说明 | 权限 |
|------|------|------|
| super_admin | 超级管理员 | 所有权限 |
| admin | 管理员 | 用户管理、团队管理、项目管理 |
| developer | 开发者 | 项目操作、任务管理 |
| user | 普通用户 | 基础功能 |

### 5.2 权限列表

| 权限 Key | 说明 |
|----------|------|
| user:read | 查看用户 |
| user:write | 创建/编辑用户 |
| user:delete | 删除用户 |
| user:block | 禁用/启用用户 |
| role:read | 查看角色 |
| role:write | 创建/编辑角色 |
| role:delete | 删除角色 |
| project:read | 查看项目 |
| project:write | 创建/编辑项目 |
| project:delete | 删除项目 |

---

## 6. 正确性属性

### 6.1 功能正确性

- 用户创建时邮箱格式必须合法且唯一
- 用户名长度 2-50 个字符
- 密码长度 8-32 个字符，需包含大小写字母和数字
- 禁用用户后该用户无法登录
- 超级管理员角色不可被删除或修改

### 6.2 安全性

- 用户密码使用 bcrypt 加密存储
- JWT 令牌有效期 24 小时
- 敏感操作需要重新验证密码
- 登录失败超过 5 次，锁定账户 15 分钟
- 所有 API 需要认证（除登录/注册/OAuth）

### 6.3 事务性

- 批量角色分配需在同一事务内完成
- 用户删除为软删除，保留数据完整性

---

## 7. 错误处理

### 7.1 错误码定义

| 错误码 | 说明 |
|--------|------|
| 10001 | 用户不存在 |
| 10002 | 邮箱已存在 |
| 10003 | 密码错误 |
| 10004 | 账户已被禁用 |
| 10005 | 无权限访问 |
| 10006 | 登录失败次数过多 |
| 10007 | 验证码无效 |
| 10008 | 角色不存在 |
| 10009 | 无法删除超级管理员 |

### 7.2 错误响应格式

```json
{
    "code": 10001,
    "message": "用户不存在",
    "details": {}
}
```

---

## 8. 测试策略

### 8.1 单元测试

- Usecase 层业务逻辑测试
- 密码加密/验证测试
- 权限校验测试

### 8.2 集成测试

- Repository 层数据库操作测试
- API 端到端测试
- JWT 认证流程测试

### 8.3 测试覆盖目标

| 层次 | 覆盖率目标 |
|------|-----------|
| Usecase | 80%+ |
| Handler | 70%+ |

---

## 9. 实施计划

### 阶段一：基础框架（1-2 天）

1. 创建 Role 和 UserRoleBinding ent schema
2. 实现 Repo 层基础 CRUD
3. 实现 Usecase 层业务逻辑
4. 实现 Handler 层 API

### 阶段二：认证授权（1-2 天）

1. 实现 JWT 认证中间件
2. 实现登录/注册 API
3. 实现权限校验中间件
4. 初始化超级管理员账号

### 阶段三：前端集成（1-2 天）

1. 创建用户管理页面
2. 实现角色管理页面
3. 集成 API 调用
4. 状态管理和权限控制

### 阶段四：测试与优化（1 天）

1. 编写单元测试和集成测试
2. 性能优化
3. 文档完善

---

## 10. 参考链接

- [ent 官方文档](https://entgo.io/)
- [Echo 框架文档](https://echo.labstack.com/)
- [JWT 官方文档](https://jwt.io/)
