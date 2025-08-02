package adder

import (
	"context"
	grpcadder "github.com/ArtiomStartev/grpc-adder/pkg/api/proto"
)

type GRPCServer struct {
	grpcadder.UnimplementedAdderServer
}

func (s *GRPCServer) Add(ctx context.Context, req *grpcadder.AddRequest) (*grpcadder.AddResponse, error) {
	return &grpcadder.AddResponse{Result: req.GetX() + req.GetY()}, nil
}
