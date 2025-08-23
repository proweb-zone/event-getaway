package main

import (
	"log"
	"net"

	"google.golang.org/grpc"

	pb "event-getaway/gen/go"
	"event-getaway/internal/server"
)

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterEventGatewayServer(s, server.NewEventGetAwayServer())

	log.Printf("Event Gateway running on %s", lis.Addr())
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
