package main

import (
	"log"
	"net"
	"os"

	inventoryv1 "github.com/Ctrl-Alt-Delusion534/go-grpc-microservice/gen/inventory/v1"
	"github.com/Ctrl-Alt-Delusion534/go-grpc-microservice/internal/platform"
	"google.golang.org/grpc"
)

func main() {
	store, err := OpenStore("inventory.db")
	if err != nil {
		log.Fatalf("failed to open inventory store: %v", err)
	}
	defer store.Close()

	port := platform.Getenv("INVENTORY_PORT", "50051")
	listener, err := net.Listen("tcp", "127.0.0.1:"+port)
	if err != nil {
		log.Fatalf("failed to listen on port %s: %v", port, err)
	}

	logger := platform.NewLogger("inventory")
	grpcServer := grpc.NewServer()
	inventoryv1.RegisterInventoryServiceServer(grpcServer, &server{store: store, log: logger})

	logger.Info("inventory service listening", "address", listener.Addr().String())
	if err := grpcServer.Serve(listener); err != nil {
		logger.Error("inventory service stopped", "error", err)
		os.Exit(1)
	}
}
