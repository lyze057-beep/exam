package main

import (
	"fmt"
	"net"
	"net/http"
	"time"

	"6/work/exam/internal/framwork/bootstrap"
	fwserver "6/work/exam/internal/framwork/server"

	"google.golang.org/grpc"
)

func main() {
	// 初始化
	if err := bootstrap.Init(); err != nil {
		panic("bootstrap init failed: " + err.Error())
	}
	// 可以在这里使用 appConfig 变量，例如配置服务器端口等
	// appConfig := nacos.GetAppConfig()

	// 启动gRPC服务（内部通信，端口50051）
	go func() {
		lis, err := net.Listen("tcp", ":50051")
		if err != nil {
			panic("Failed to listen: " + err.Error())
		}
		grpcServer := grpc.NewServer()
		// 注册 OrderService（实现已在 internal/framwork/server 中）
		fwserver.RegisterOrderService(grpcServer)
		fmt.Println("gRPC server started on :50051")
		if err := grpcServer.Serve(lis); err != nil {
			panic("Failed to serve: " + err.Error())
		}
	}()

	// 启动HTTP服务（外部访问，端口8080）
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "ok", "protocol": "http"}`))
	})

	server := &http.Server{
		Addr:         ":8080",
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	fmt.Println("HTTP server starting on :8080")
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		panic("server start failed: " + err.Error())
	}
}
