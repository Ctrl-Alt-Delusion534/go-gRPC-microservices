package main

import (
	"context"
	"errors"
	"log/slog"

	inventoryv1 "github.com/Ctrl-Alt-Delusion534/go-grpc-microservice/gen/inventory/v1"
	ordersv1 "github.com/Ctrl-Alt-Delusion534/go-grpc-microservice/gen/orders/v1"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type server struct {
	ordersv1.UnimplementedOrdersServiceServer
	store     *OrderStore
	inventory inventoryv1.InventoryServiceClient
	log       *slog.Logger
}

func (s *server) CreateOrder(ctx context.Context, req *ordersv1.CreateOrderRequest) (*ordersv1.CreateOrderResponse, error) {
	if req.GetSku() == "" || req.GetQuantity() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "sku and quantity are required")
	}

	orderStatus := StatusConfirmed
	_, err := s.inventory.ReserveStock(ctx, &inventoryv1.ReserveStockRequest{
		Sku:      req.GetSku(),
		Quantity: req.GetQuantity(),
	})
	if err != nil {
		orderStatus = StatusRejected
	}

	order := &Order{
		ID:       uuid.NewString(),
		SKU:      req.GetSku(),
		Quantity: req.GetQuantity(),
		Status:   orderStatus,
	}
	if err := s.store.Create(ctx, order); err != nil {
		s.log.Error("create order", "id", order.ID, "error", err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	if orderStatus == StatusRejected {
		s.log.Warn("order rejected", "id", order.ID, "sku", order.SKU, "quantity", order.Quantity)
		return nil, err
	}

	s.log.Info("order created", "id", order.ID, "sku", order.SKU, "quantity", order.Quantity)
	return &ordersv1.CreateOrderResponse{
		Id:        order.ID,
		Sku:       order.SKU,
		Quantity:  order.Quantity,
		Status:    order.Status,
		CreatedAt: order.CreatedAt,
	}, nil
}

func (s *server) GetOrder(ctx context.Context, req *ordersv1.GetOrderRequest) (*ordersv1.GetOrderResponse, error) {
	if req.GetId() == "" {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}

	order, err := s.store.Get(ctx, req.GetId())
	if errors.Is(err, ErrOrderNotFound) {
		return nil, status.Error(codes.NotFound, err.Error())
	}
	if err != nil {
		s.log.Error("get order", "id", req.GetId(), "error", err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &ordersv1.GetOrderResponse{
		Id:        order.ID,
		Sku:       order.SKU,
		Quantity:  order.Quantity,
		Status:    order.Status,
		CreatedAt: order.CreatedAt,
	}, nil
}

func (s *server) SetStatus(ctx context.Context, req *ordersv1.SetStatusRequest) (*ordersv1.SetStatusResponse, error) {
	if req.GetId() == "" || req.GetStatus() == "" {
		return nil, status.Error(codes.InvalidArgument, "id and status are required")
	}

	err := s.store.SetStatus(ctx, req.GetId(), req.GetStatus())
	if errors.Is(err, ErrInvalidStatus) {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if errors.Is(err, ErrOrderNotFound) {
		return nil, status.Error(codes.NotFound, err.Error())
	}
	if err != nil {
		s.log.Error("set order status", "id", req.GetId(), "status", req.GetStatus(), "error", err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &ordersv1.SetStatusResponse{Id: req.GetId(), Status: req.GetStatus()}, nil
}
