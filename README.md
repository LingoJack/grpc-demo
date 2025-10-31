# gRPC 用户服务

这是一个基于gRPC的用户管理服务示例，实现了完整的用户CRUD操作。

## 项目结构

```
grpc-learning/
├── proto/           # Protobuf定义文件
│   ├── user.proto   # 用户服务proto定义
│   └── model/       # 生成的代码
├── server.go        # gRPC服务器实现
├── client.go        # gRPC客户端示例
├── main.go          # 服务器启动入口
├── go.mod           # Go模块定义
└── README.md        # 项目说明
```

## 服务功能

- **GetUser**: 根据用户ID获取用户信息
- **CreateUser**: 创建新用户
- **ListUsers**: 获取所有用户列表
- **DeleteUser**: 删除用户

## 快速开始

### 1. 启动gRPC服务器

```bash
# 启动服务器（监听50051端口）
go run main.go server.go
```

服务器启动后，你将看到类似以下的输出：
```
2025/10/31 15:17:42 gRPC服务器启动成功，监听端口: 50051
```

### 2. 运行客户端测试

在另一个终端窗口中运行客户端：

```bash
# 运行客户端测试
go run client.go
```

客户端将执行完整的测试流程：
- 创建两个用户
- 获取用户信息
- 列出所有用户
- 删除用户
- 验证删除结果

## API接口说明

### GetUser
根据用户ID获取用户详细信息。

**请求**:
```protobuf
message GetUserRequest {
  string id = 1;
}
```

**响应**:
```protobuf
message UserResponse {
  User user = 1;
}
```

### CreateUser
创建新用户。

**请求**:
```protobuf
message CreateUserRequest {
  string name = 1;
  string email = 2;
  int32 age = 3;
  bool gender = 4;
}
```

**响应**:
```protobuf
message UserResponse {
  User user = 1;
}
```

### ListUsers
获取所有用户列表。

**请求**:
```protobuf
message ListUsersRequest {}
```

**响应**:
```protobuf
message ListUsersResponse {
  repeated User users = 1;
}
```

### DeleteUser
删除指定用户。

**请求**:
```protobuf
message DeleteUserRequest {
  string id = 1;
}
```

**响应**:
```protobuf
message DeleteUserResponse {
  bool success = 1;
}
```

## 数据模型

用户数据模型定义：

```protobuf
message User {
  string id = 1;      // 用户ID（自动生成）
  string name = 2;    // 用户姓名
  string email = 3;   // 用户邮箱（唯一）
  int32 age = 4;      // 用户年龄
  bool gender = 5;    // 用户性别（true: 男, false: 女）
}
```

## 错误处理

服务包含完整的错误处理机制：
- 用户不存在时返回错误
- 邮箱重复时返回错误
- 并发安全的用户操作

## 技术栈

- **gRPC**: Google的高性能RPC框架
- **Protocol Buffers**: 高效的数据序列化
- **Go**: 后端编程语言
- **并发安全**: 使用sync.RWMutex保证线程安全

## 开发说明

### 重新生成proto代码

如果修改了proto文件，需要重新生成代码：

```bash
# 运行生成脚本
./generate.sh
```

### 添加新的API

1. 在`proto/user.proto`中添加新的消息和服务定义
2. 运行`./generate.sh`重新生成代码
3. 在`server.go`中实现新的服务方法
4. 在`client.go`中添加相应的测试代码

## 性能特点

- **高性能**: 基于gRPC的二进制协议
- **类型安全**: 强类型系统减少运行时错误
- **可扩展**: 易于添加新的API接口
- **并发安全**: 多线程安全的用户操作