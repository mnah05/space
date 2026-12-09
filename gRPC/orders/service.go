package main

import (
	"context"
	"sync"

	pb "grpc/orderspb"
)

type OrderService struct {
	mu     sync.RWMutex
	nextID int32
	orders []*pb.Order
}

func NewOrderService() *OrderService {
	return &OrderService{nextID: 1}
}

func (s *OrderService) CreateOrder(
	ctx context.Context,
	customerID int32,
	productID int32,
	quantity int32,
) (*pb.Order, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// 4. The service assigns an ID and stores the order in memory.
	order := &pb.Order{
		OrderId:    s.nextID,
		CustomerId: customerID,
		ProductId:  productID,
		Quantity:   quantity,
	}
	s.nextID++
	s.orders = append(s.orders, order)

	return order, nil
}

func (s *OrderService) GetOrders(
	ctx context.Context,
	customerID int32,
) ([]*pb.Order, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	// 4. The service collects this customer's orders from in-memory state.
	var result []*pb.Order
	for _, order := range s.orders {
		if order.CustomerId == customerID {
			result = append(result, order)
		}
	}

	return result, nil
}
