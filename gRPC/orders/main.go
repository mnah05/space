package main

import (
	"log"
	"net"

	"google.golang.org/grpc"
)

func main() {
	listener, err := net.Listen("tcp", ":9000")
	if err != nil {
		log.Fatal(err)
	}

	server := grpc.NewServer()

	orderService := NewOrderService()
	RegisterOrderService(server, orderService)

	log.Println("gRPC server listening on :9000")
	if err := server.Serve(listener); err != nil {
		log.Fatal(err)
	}
}
