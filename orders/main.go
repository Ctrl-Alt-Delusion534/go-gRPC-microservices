package main

import (
	"log"
	"net"
	"os"

	inventoryv1 "github.com/Ctrl-Alt-Delusion534/go-grpc-microservice/gen/inventory/v1"
	ordersv1 "github.com/Ctrl-Alt-Delusion534/go-grpc-microservice/gen/orders/v1"
	"github.com/Ctrl-Alt-Delusion534/go-grpc-microservice/internal/platform"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	store, err := OpenOrderStore("orders.db")
	if err != nil {
		log.Fatalf("failed to open orders store: %v", err)
	}
	defer store.Close()

	inventoryAddress := platform.Getenv("INVENTORY_ADDRESS", "127.0.0.1:50051")
	inventoryConn, err := grpc.NewClient(inventoryAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("failed to connect to inventory service: %v", err)
	}
	defer inventoryConn.Close()

	port := platform.Getenv("ORDERS_PORT", "50052")
	listener, err := net.Listen("tcp", "127.0.0.1:"+port)
	if err != nil {
		log.Fatalf("failed to listen on port %s: %v", port, err)
	}

	logger := platform.NewLogger("orders")
	grpcServer := grpc.NewServer()
	ordersv1.RegisterOrdersServiceServer(grpcServer, &server{
		store:     store,
		inventory: inventoryv1.NewInventoryServiceClient(inventoryConn),
		log:       logger,
	})

	logger.Info("orders service listening", "address", listener.Addr().String())
	if err := grpcServer.Serve(listener); err != nil {
		logger.Error("orders service stopped", "error", err)
		os.Exit(1)
	}
}
