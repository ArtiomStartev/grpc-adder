package main

import (
	"github.com/ArtiomStartev/grpc-adder/pkg/api/adder"
	grpcadder "github.com/ArtiomStartev/grpc-adder/pkg/api/proto"
	"google.golang.org/grpc"
	"log"
	"net"
)

func main() {
	s := grpc.NewServer()
	srv := &adder.GRPCServer{}
	grpcadder.RegisterAdderServer(s, srv)

	lis, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal(err)
	}

	if err = s.Serve(lis); err != nil {
		log.Fatal(err)
	}
}
