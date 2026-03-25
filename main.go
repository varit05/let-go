package main

import (
	"log"
	"net"

	conditionpb "letgo/proto"
	"letgo/services"

	"google.golang.org/grpc"
)

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()

	evaluateService := services.NewEvaluateService()
	conditionpb.RegisterConditionServiceServer(grpcServer, evaluateService)

	log.Println("gRPC server listening on :50051")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
