package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"sync"

	pb "github.com/sanki92/grpc-todo/proto"
	"google.golang.org/grpc"
)

type todoServer struct {
	pb.UnimplementedTodoServiceServer
	mu    sync.Mutex
	tasks []string
}

func (s *todoServer) AddTodo(ctx context.Context, req *pb.AddTodoRequest) (*pb.AddTodoResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.tasks = append(s.tasks, req.GetTask())
	log.Printf("Added task :%s", req.GetTask())

	return &pb.AddTodoResponse{Status: "Task added successfully"}, nil
}

func (s *todoServer) ListTodos(ctx context.Context, req *pb.ListTodosRequest) (*pb.ListTodosResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return &pb.ListTodosResponse{Tasks: s.tasks}, nil
}

func main() {
	lis, err := net.Listen("tcp",":50051")
	if err !=nil{
		log.Fatalf("Failed to listen %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterTodoServiceServer(grpcServer, &todoServer{})

	fmt.Println("Server is running on :50051")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to listen %v", err)
	}

}
