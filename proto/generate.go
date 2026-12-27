package proto

// This file holds the generate commands so everyone generates the same code.
// Run protoc for the inventory contract.
//go:generate protoc --proto_path=. --go_out=../gen --go_opt=paths=source_relative --go-grpc_out=../gen --go-grpc_opt=paths=source_relative inventory/v1/inventory.proto

// Run protoc for the orders contract.
//go:generate protoc --proto_path=. --go_out=../gen --go_opt=paths=source_relative --go-grpc_out=../gen --go-grpc_opt=paths=source_relative orders/v1/orders.proto
