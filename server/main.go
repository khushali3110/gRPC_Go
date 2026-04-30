package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"time"

	"github.com/soheilhy/cmux"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	pb "intern-service/gen" 
)

type server struct {
	pb.UnimplementedInternServiceServer
}

type RequestData struct {
	ID string `json:"id"`
}

type ResponseData struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type ResponseList struct {
	Interns []ResponseData `json:"interns"`
}

func (s *server) GetIntern(ctx context.Context, req *pb.InternRequest) (*pb.InternListResponse, error) {
    fmt.Printf("Received gRPC request for ID: %s\n", req.Id)

    data := []*pb.InternResponse{
        {Id: "101", Name: "Khushali", Email: "khushali@example.com"},
        {Id: "102", Name: "Rahul", Email: "rahul@test.com"},
        {Id: "103", Name: "Sneha", Email: "sneha@test.com"},
    }

    return &pb.InternListResponse{Interns: data}, nil
}

func handleRESTIntern(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST method is allowed", http.StatusMethodNotAllowed)
		return
	}

	var req RequestData
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	fmt.Printf("Received REST request for ID: %s\n", req.ID)

	
	interns := []ResponseData{
		{ID: "101", Name: "Khushali", Email: "khushali@example.com"},
		{ID: "102", Name: "Rahul", Email: "rahul@test.com"},
		{ID: "103", Name: "Sneha", Email: "sneha@test.com"},
	}

	response := ResponseList{Interns: interns}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func main() {
	listener, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen on port 50051: %v", err)
	}

	m := cmux.New(listener)

	
	grpcListener := m.MatchWithWriters(cmux.HTTP2MatchHeaderFieldSendSettings("content-type", "application/grpc"))
	httpListener := m.Match(cmux.HTTP1Fast())

	
	grpcServer := grpc.NewServer()
	pb.RegisterInternServiceServer(grpcServer, &server{})
	reflection.Register(grpcServer)

	
	httpServer := &http.Server{
		Handler:      http.HandlerFunc(handleRESTIntern),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	
	mux := http.NewServeMux()
	mux.HandleFunc("/api/intern", handleRESTIntern)
	mux.HandleFunc("/", handleRESTIntern)
	httpServer.Handler = mux

	fmt.Println("Server is running on port 50051...")
	fmt.Println("gRPC: localhost:50051")
	fmt.Println("REST: POST http://localhost:50051/api/intern")
	fmt.Println("REST: POST http://localhost:50051/")

	go grpcServer.Serve(grpcListener)
	go httpServer.Serve(httpListener)

	if err := m.Serve(); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}