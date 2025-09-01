package main

import (
	"context"
	"fmt"
	"log"
	"time"

	pb "github.com/sanki92/grpc-todo/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conn, err := grpc.NewClient("localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewTodoServiceClient(conn)

	_, _ = client.AddTodo(ctx, &pb.AddTodoRequest{Task: "Buy random xyz"})
	_, _ = client.AddTodo(ctx, &pb.AddTodoRequest{Task: "Buy random abc"})

	res, err := client.ListTodos(ctx, &pb.ListTodosRequest{})
	if err != nil {
		log.Fatalf("Failed to listen %v", err)
	}

	fmt.Println("Your tasks: ")
	for i, task := range res.GetTasks() {
		fmt.Printf("%d. %s\n", i+1, task)
	}
}
