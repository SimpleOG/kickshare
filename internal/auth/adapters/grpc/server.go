package grpc

import (
	"context"

	authv1 "github.com/SimpleOG/kickshare/gen/go/kickshare/auth/v1"
	"github.com/SimpleOG/kickshare/internal/auth/domain"
	"github.com/SimpleOG/kickshare/internal/auth/usecase"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Server struct {
	register *usecase.Register
	login    *usecase.Login
	log      *zap.Logger
}

func NewServer(register *usecase.Register, login *usecase.Login, log *zap.Logger) *Server {
	return &Server{register: register, login: login, log: log}
}
func (s *Server) Register(ctx context.Context, req *authv1.RegisterRequest) (*authv1.RegisterResponse, error) {
	if req == nil || req.Email == "" || req.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "email and password are required")
	}
	u, err := s.register.Handle(ctx, usecase.RegisterCmd{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		return nil, toGRPCError(s.log, err)
	}
	return &authv1.RegisterResponse{User: userToProto(u)}, nil
}

func userToProto(u *domain.User) *authv1.User {
	roles := make([]string, len(u.Roles))
	for i, r := range u.Roles {
		roles[i] = string(r)
	}
	return &authv1.User{
		Id:            u.ID.String(),
		Email:         u.Email,
		Roles:         roles,
		Status:        string(u.Status),
		BlockedReason: u.BlockedReason,
		CreatedAt:     timestamppb.New(u.CreatedAt),
	}
}
func (s *Server) Login(ctx context.Context, req *authv1.LoginRequest) (*authv1.TokenPair, error) {
	if req == nil || req.Email == "" || req.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "email and password are required")
	}

	pair, err := s.login.Handle(ctx, usecase.LoginCmd{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		return nil, toGRPCError(s.log, err)
	}

	return tokenPairToProto(pair), nil
}
func tokenPairToProto(p domain.TokenPair) *authv1.TokenPair {
	return &authv1.TokenPair{
		AccessToken:      p.AccessToken,
		AccessExpiresAt:  timestamppb.New(p.AccessExpiresAt),
		RefreshToken:     p.RefreshToken,
		RefreshExpiresAt: timestamppb.New(p.RefreshExpiresAt),
	}
}
