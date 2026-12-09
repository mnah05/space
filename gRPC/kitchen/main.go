package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	pb "grpc/orderspb"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, err := grpc.NewClient(
		"localhost:9000",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	orderClient := pb.NewOrderServiceClient(conn)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /orders", func(w http.ResponseWriter, r *http.Request) {
		// 1. Kitchen receives the HTTP request and decodes its JSON body.
		var body struct {
			CustomerID int32 `json:"customer_id"`
			ProductID  int32 `json:"product_id"`
			Quantity   int32 `json:"quantity"`
		}

		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "invalid JSON body", http.StatusBadRequest)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		// 2. Kitchen forwards the order to the orders service over gRPC.
		result, err := orderClient.CreateOrder(ctx, &pb.CreateOrderRequest{
			CustomerId: body.CustomerID,
			ProductId:  body.ProductID,
			Quantity:   body.Quantity,
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}

		// 6. Kitchen returns the gRPC result to the HTTP caller as JSON.
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(result)
	})
	mux.HandleFunc("GET /orders", func(w http.ResponseWriter, r *http.Request) {
		// 1. Kitchen reads the customer ID from the HTTP query string.
		customerID, err := strconv.ParseInt(r.URL.Query().Get("customer_id"), 10, 32)
		if err != nil {
			http.Error(w, "provide a valid customer_id", http.StatusBadRequest)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		// 2. Kitchen asks the orders service for this customer's orders.
		result, err := orderClient.GetOrders(ctx, &pb.GetOrdersRequest{
			CustomerId: int32(customerID),
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}

		// 6. Kitchen returns the gRPC result to the HTTP caller as JSON.
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(result)
	})
	log.Println("Kitchen HTTP server listening on :1000")
	log.Fatal(http.ListenAndServe(":1000", mux))
}
