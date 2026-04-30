package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"google.golang.org/grpc"
	pb "intern-service/gen"
)

func main() {
	
	conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
	if err != nil {
		log.Fatalf("Failed to connect to server: %v", err)
	}
	defer conn.Close()

	
	client := pb.NewInternServiceClient(conn)

	
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	
	req := &pb.InternRequest{Id: "101"}
	resp, err := client.GetIntern(ctx, req)
	if err != nil {
		log.Fatalf("Error calling GetIntern: %v", err)
	}


	fmt.Println("Response from server:")
	for _, intern := range resp.Interns {
		fmt.Printf("ID: %s, Name: %s, Email: %s\n", intern.Id, intern.Name, intern.Email)
	}
}
