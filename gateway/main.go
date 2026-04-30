package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"google.golang.org/grpc"
	pb "intern-service/gen"
)

var grpcClient pb.InternServiceClient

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

func init() {
	// Connect to gRPC server
	conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
	if err != nil {
		log.Fatalf("Failed to connect to gRPC server: %v", err)
	}
	grpcClient = pb.NewInternServiceClient(conn)
}

func handleGetIntern(w http.ResponseWriter, r *http.Request) {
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

	// Call gRPC service
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	grpcReq := &pb.InternRequest{Id: req.ID}
	grpcResp, err := grpcClient.GetIntern(ctx, grpcReq)
	if err != nil {
		http.Error(w, fmt.Sprintf("gRPC error: %v", err), http.StatusInternalServerError)
		return
	}

	// Convert gRPC response to REST response
	var interns []ResponseData
	for _, intern := range grpcResp.Interns {
		interns = append(interns, ResponseData{
			ID:    intern.Id,
			Name:  intern.Name,
			Email: intern.Email,
		})
	}

	response := ResponseList{Interns: interns}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func main() {
	http.HandleFunc("/api/intern", handleGetIntern)

	fmt.Println("REST API Gateway running on http://localhost:8080")
	fmt.Println("POST to http://localhost:8080/api/intern with JSON: {\"id\": \"101\"}")
	
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("Failed to start REST server: %v", err)
	}
}
