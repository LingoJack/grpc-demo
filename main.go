package main

import (
	"context"
	"log"
	"net"
	"strings"
	"time"

	"grpc-learning/proto/model"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
)

// IP白名单 - 允许访问的IP地址列表
var allowedIPs = []string{
	"127.0.0.1",    // 本地回环地址
	"::1",          // IPv6本地回环地址
	"192.168.1.",  // 内网网段（示例）
}

// IP过滤拦截器 - 基于IP地址进行访问控制
func ipFilterInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	// 获取客户端信息
	p, ok := peer.FromContext(ctx)
	if !ok {
		return nil, status.Errorf(codes.PermissionDenied, "无法获取客户端信息")
	}

	// 提取客户端IP地址
	clientIP := p.Addr.String()
	// 去除端口号，只保留IP地址
	if colonIndex := strings.LastIndex(clientIP, ":"); colonIndex != -1 {
		clientIP = clientIP[:colonIndex]
	}

	// 检查IP是否在白名单中
	isAllowed := false
	for _, allowedIP := range allowedIPs {
		if strings.HasPrefix(clientIP, allowedIP) {
			isAllowed = true
			break
		}
	}

	// 如果IP不在白名单中，拒绝请求
	if !isAllowed {
		log.Printf("IP访问被拒绝 - 客户端IP: %s, 方法: %s", clientIP, info.FullMethod)
		return nil, status.Errorf(codes.PermissionDenied, "IP地址 %s 无访问权限", clientIP)
	}

	log.Printf("IP访问通过 - 客户端IP: %s, 方法: %s", clientIP, info.FullMethod)
	
	// IP验证通过，继续处理请求
	return handler(ctx, req)
}

// 日志拦截器 - 记录请求和响应信息
func loggingInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	// 记录请求开始时间
	start := time.Now()
	
	// 记录请求信息
	log.Printf("gRPC请求开始 - 方法: %s, 请求时间: %s", info.FullMethod, start.Format("2006-01-02 15:04:05"))
	
	// 调用实际的gRPC方法
	resp, err := handler(ctx, req)
	
	// 记录响应信息
	duration := time.Since(start)
	if err != nil {
		log.Printf("gRPC请求失败 - 方法: %s, 耗时: %v, 错误: %v", info.FullMethod, duration, err)
	} else {
		log.Printf("gRPC请求成功 - 方法: %s, 耗时: %v", info.FullMethod, duration)
	}
	
	return resp, err
}

func main() {
	// 创建gRPC服务器并配置链式拦截器（先IP过滤，后日志记录）
	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			ipFilterInterceptor,   // 第一层：IP过滤
			loggingInterceptor,    // 第二层：日志记录
		),
	)

	// 创建用户服务实例
	userService := NewUserServiceServer()

	// 注册用户服务
	model.RegisterUserServiceServer(grpcServer, userService)

	// 监听端口
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("监听端口失败: %v", err)
	}

	log.Printf("gRPC服务器启动成功，监听端口: 50051")

	// 启动服务器
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("启动gRPC服务器失败: %v", err)
	}
}
