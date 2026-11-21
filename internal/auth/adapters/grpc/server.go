package grpc

import (
	"context"

	authv1 "github.com/SimpleOG/kickshare/gen/go/kickshare/auth/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct{}

func NewServer() *Server { return &Server{} }

func (s *Server) Register(ctx context.Context, req *authv1.RegisterRequest) (*authv1.RegisterResponse, error) {
	return nil, status.Error(codes.Unimplemented, "not implemented yet")
}
