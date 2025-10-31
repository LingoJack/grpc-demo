package main

import (
	"context"
	"log"
	"time"

	"grpc-learning/proto/model"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// 连接到gRPC服务器
	conn, err := grpc.Dial("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("连接服务器失败: %v", err)
	}
	defer conn.Close()

	// 创建客户端
	client := model.NewUserServiceClient(conn)

	// 设置超时上下文
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 测试创建用户
	log.Println("=== 测试创建用户 ===")
	createResp, err := client.CreateUser(ctx, &model.CreateUserRequest{
		Name:   "张三",
		Email:  "zhangsan@example.com",
		Age:    25,
		Gender: true,
	})
	if err != nil {
		log.Printf("创建用户失败: %v", err)
	} else {
		log.Printf("创建用户成功: ID=%s, Name=%s", createResp.User.Id, createResp.User.Name)
	}

	// 测试创建第二个用户
	createResp2, err := client.CreateUser(ctx, &model.CreateUserRequest{
		Name:   "李四",
		Email:  "lisi@example.com",
		Age:    30,
		Gender: false,
	})
	if err != nil {
		log.Printf("创建用户失败: %v", err)
	} else {
		log.Printf("创建用户成功: ID=%s, Name=%s", createResp2.User.Id, createResp2.User.Name)
	}

	// 测试获取用户
	log.Println("\n=== 测试获取用户 ===")
	getResp, err := client.GetUser(ctx, &model.GetUserRequest{Id: createResp.User.Id})
	if err != nil {
		log.Printf("获取用户失败: %v", err)
	} else {
		log.Printf("获取用户成功: ID=%s, Name=%s, Email=%s",
			getResp.User.Id, getResp.User.Name, getResp.User.Email)
	}

	// 测试获取用户列表
	log.Println("\n=== 测试获取用户列表 ===")
	listResp, err := client.ListUsers(ctx, &model.ListUsersRequest{})
	if err != nil {
		log.Printf("获取用户列表失败: %v", err)
	} else {
		log.Printf("用户列表: 共%d个用户", len(listResp.Users))
		for _, user := range listResp.Users {
			log.Printf("  - ID=%s, Name=%s, Email=%s, Age=%d",
				user.Id, user.Name, user.Email, user.Age)
		}
	}

	// 测试删除用户
	log.Println("\n=== 测试删除用户 ===")
	deleteResp, err := client.DeleteUser(ctx, &model.DeleteUserRequest{Id: createResp.User.Id})
	if err != nil {
		log.Printf("删除用户失败: %v", err)
	} else {
		log.Printf("删除用户结果: %v", deleteResp.Success)
	}

	// 再次获取用户列表验证删除
	log.Println("\n=== 验证删除结果 ===")
	listResp2, err := client.ListUsers(ctx, &model.ListUsersRequest{})
	if err != nil {
		log.Printf("获取用户列表失败: %v", err)
	} else {
		log.Printf("删除后用户列表: 共%d个用户", len(listResp2.Users))
		for _, user := range listResp2.Users {
			log.Printf("  - ID=%s, Name=%s", user.Id, user.Name)
		}
	}

	log.Println("\n=== 测试完成 ===")
}
