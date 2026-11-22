package grpc

import (
	"errors"

	"github.com/SimpleOG/kickshare/internal/auth/domain"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Оборачивание доменных ошибок в grpc ошибки
func toGRPCError(log *zap.Logger, err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalidEmail),
		errors.Is(err, domain.ErrWeakPassword):
		return status.Error(codes.InvalidArgument, err.Error())

	case errors.Is(err, domain.ErrEmailTaken):
		return status.Error(codes.AlreadyExists, err.Error())

	case errors.Is(err, domain.ErrUserNotFound),
		errors.Is(err, domain.ErrTokenNotFound):
		return status.Error(codes.NotFound, err.Error())

	case errors.Is(err, domain.ErrInvalidCredentials),
		errors.Is(err, domain.ErrTokenExpired),
		errors.Is(err, domain.ErrTokenRevoked),
		errors.Is(err, domain.ErrTokenReused):
		return status.Error(codes.Unauthenticated, err.Error())

	case errors.Is(err, domain.ErrUserBlocked):
		return status.Error(codes.PermissionDenied, err.Error())
	default:
		//Все
		log.Error("unhandled error", zap.Error(err))
		return status.Error(codes.Internal, "internal error")
	}
}
