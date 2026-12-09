package main

import (
	"context"
	pb "grpc/orderspb"

	"google.golang.org/grpc"
)

type OrdersGRPCHandler struct {
	pb.UnimplementedOrderServiceServer
	orders *OrderService
}

func RegisterOrderService(server *grpc.Server, orders *OrderService) {
	pb.RegisterOrderServiceServer(server, &OrdersGRPCHandler{orders: orders})
}

func (h *OrdersGRPCHandler) CreateOrder(ctx context.Context, req *pb.CreateOrderRequest) (*pb.CreateOrderResponse, error) {
	// 3. The handler turns the RPC request into an order service call.
	_, err := h.orders.CreateOrder(
		ctx,
		req.GetCustomerId(),
		req.GetProductId(),
		req.GetQuantity(),
	)
	if err != nil {
		return nil, err
	}
	// 5. The handler turns the service result into the gRPC response.
	return &pb.CreateOrderResponse{Status: "success"}, nil
}
func (h *OrdersGRPCHandler) GetOrders(
	ctx context.Context,
	req *pb.GetOrdersRequest,
) (*pb.GetOrdersResponse, error) {
	// 3. The handler asks the order service for the requested customer's orders.
	orders, err := h.orders.GetOrders(ctx, req.GetCustomerId())
	if err != nil {
		return nil, err
	}

	// 5. The handler returns the service result through gRPC.
	return &pb.GetOrdersResponse{Orders: orders}, nil
}
