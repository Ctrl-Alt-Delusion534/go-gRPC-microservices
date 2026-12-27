package main

import (
	"context"
	"errors"
	"log/slog"

	inventoryv1 "github.com/Ctrl-Alt-Delusion534/go-grpc-microservice/gen/inventory/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

//the gRPC adapter

type server struct {
	inventoryv1.UnimplementedInventoryServiceServer
	store *Store
	log   *slog.Logger
}

func (s *server) CheckStock(ctx context.Context, req *inventoryv1.CheckStockRequest) (*inventoryv1.CheckStockResponse, error) {
	n, err := s.store.CheckStock(ctx, req.GetSku())
	if err != nil {
		return nil, s.toStatus(err)
	}
	return &inventoryv1.CheckStockResponse{Sku: req.GetSku(), Available: n}, nil
}

func (s *server) ReserveStock(ctx context.Context, req *inventoryv1.ReserveStockRequest) (*inventoryv1.ReserveStockResponse, error) {
	remaining, err := s.store.Reserve(ctx, req.GetSku(), req.GetQuantity())
	if err != nil {
		return nil, s.toStatus(err)
	}
	return &inventoryv1.ReserveStockResponse{Sku: req.GetSku(), Remaining: remaining}, nil
}

func (s *server) toStatus(err error) error {
	switch {
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, err.Error())
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, err.Error())
	case errors.Is(err, ErrInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, ErrInsufficientStock):
		return status.Error(codes.ResourceExhausted, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}
