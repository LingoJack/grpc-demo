package main

import (
	"context"
	"fmt"
	"log"
	"sync"

	"grpc-learning/proto/model"
)

// UserServiceServer 实现用户服务
type UserServiceServer struct {
	model.UnimplementedUserServiceServer
	mu    sync.RWMutex
	users map[string]*model.User
}

// NewUserServiceServer 创建新的用户服务实例
func NewUserServiceServer() *UserServiceServer {
	return &UserServiceServer{
		users: make(map[string]*model.User),
	}
}

// generateID 生成用户ID
func (s *UserServiceServer) generateID() string {
	return fmt.Sprintf("user_%d", len(s.users)+1)
}

// GetUser 根据ID获取用户信息
func (s *UserServiceServer) GetUser(ctx context.Context, req *model.GetUserRequest) (*model.UserResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, exists := s.users[req.Id]
	if !exists {
		return nil, fmt.Errorf("用户不存在: %s", req.Id)
	}

	return &model.UserResponse{User: user}, nil
}

// CreateUser 创建新用户
func (s *UserServiceServer) CreateUser(ctx context.Context, req *model.CreateUserRequest) (*model.UserResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 检查邮箱是否已存在
	for _, user := range s.users {
		if user.Email == req.Email {
			return nil, fmt.Errorf("邮箱已存在: %s", req.Email)
		}
	}

	// 创建新用户
	user := &model.User{
		Id:     s.generateID(),
		Name:   req.Name,
		Email:  req.Email,
		Age:    req.Age,
		Gender: req.Gender,
	}

	s.users[user.Id] = user

	log.Printf("创建用户成功: ID=%s, Name=%s, Email=%s", user.Id, user.Name, user.Email)
	return &model.UserResponse{User: user}, nil
}

// ListUsers 获取所有用户列表
func (s *UserServiceServer) ListUsers(ctx context.Context, req *model.ListUsersRequest) (*model.ListUsersResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	users := make([]*model.User, 0, len(s.users))
	for _, user := range s.users {
		users = append(users, user)
	}

	log.Printf("获取用户列表成功: 共%d个用户", len(users))
	return &model.ListUsersResponse{Users: users}, nil
}

// DeleteUser 删除用户
func (s *UserServiceServer) DeleteUser(ctx context.Context, req *model.DeleteUserRequest) (*model.DeleteUserResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	user, exists := s.users[req.Id]
	if !exists {
		return &model.DeleteUserResponse{Success: false}, fmt.Errorf("用户不存在: %s", req.Id)
	}

	delete(s.users, req.Id)
	log.Printf("删除用户成功: ID=%s, Name=%s", user.Id, user.Name)
	return &model.DeleteUserResponse{Success: true}, nil
}