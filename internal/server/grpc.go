package server

import (
	"context"
	"log"
	"net"
	"strings"

	"google.golang.org/grpc"

	"github.com/choex2025-ops/choex-auth/internal/config"
	"github.com/choex2025-ops/choex-auth/internal/service"
	authpb "github.com/choex2025-ops/choex-proto/gen/auth/v1"
)

type AuthServer struct {
	authpb.UnimplementedAuthServiceServer
	svc *service.AuthService
}

func Run(cfg *config.Config) {
	lis, err := net.Listen("tcp", ":"+cfg.GRPCPort)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	s := grpc.NewServer()
	authpb.RegisterAuthServiceServer(s, &AuthServer{svc: service.New(cfg)})
	log.Printf("Auth service listening on :%s", cfg.GRPCPort)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}

func (s *AuthServer) Register(ctx context.Context, req *authpb.RegisterRequest) (*authpb.AuthResponse, error) {
	token, uid, uname, email, err := s.svc.Register(req.Username, req.Email, req.Password)
	if err != nil {
		if strings.Contains(err.Error(), "already") {
			return nil, err
		}
		return nil, err
	}
	return &authpb.AuthResponse{Token: token, UserId: uid, Username: uname, Email: email}, nil
}

func (s *AuthServer) Login(ctx context.Context, req *authpb.LoginRequest) (*authpb.AuthResponse, error) {
	token, uid, uname, email, err := s.svc.Login(req.Email, req.Password)
	if err != nil {
		return nil, err
	}
	return &authpb.AuthResponse{Token: token, UserId: uid, Username: uname, Email: email}, nil
}

func (s *AuthServer) ValidateToken(ctx context.Context, req *authpb.ValidateTokenRequest) (*authpb.ValidateTokenResponse, error) {
	valid, uid, email := s.svc.ValidateToken(req.Token)
	return &authpb.ValidateTokenResponse{Valid: valid, UserId: uid, Email: email}, nil
}
