package grpcx

import (
	"context"
	"fmt"
	"net"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
)

func NewServer(log *zap.Logger, extra ...grpc.UnaryServerInterceptor) *grpc.Server {
	interceptors := append([]grpc.UnaryServerInterceptor{
		RecoveryInterceptor(log),
		LoggingInterceptor(log),
	}, extra...)

	s := grpc.NewServer(
		grpc.ChainUnaryInterceptor(interceptors...),
		grpc.KeepaliveParams(keepalive.ServerParameters{
			MaxConnectionIdle: 5 * time.Minute,
			Time:              30 * time.Second,
			Timeout:           10 * time.Second,
		}),
	)

	// Без reflection grpcurl не сможет узнать список методов,
	// и придётся каждый раз указывать ему .proto-файл руками
	reflection.Register(s)

	return s
}

func Serve(ctx context.Context, s *grpc.Server, addr string, log *zap.Logger) error {
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen %s: %w", addr, err)
	}
	//завершение процессов
	go func() {
		<-ctx.Done()
		log.Info("grpc shutting down")
		// так как graceful ждет окочания всех вызовов, то какой то вызов без таймаута может навсегда зависнуть, поэтому доп.таймер на завершение
		stopped := make(chan struct{})
		go func() {
			s.GracefulStop()
			close(stopped)
		}()

		select {
		case <-stopped:
		case <-time.After(15 * time.Second):
			log.Warn("grpc graceful stop timed out, forcing")
			s.Stop()
		}
	}()

	log.Info("grpc listening", zap.String("addr", addr))
	return s.Serve(lis) // блокируется; после остановки вернёт nil
}

// RecoveryInterceptor превращает панику в ошибку, чтобы процесс не падал.
func RecoveryInterceptor(log *zap.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler) (resp any, err error) {

		defer func() {
			if r := recover(); r != nil {
				log.Error("panic in handler",
					zap.String("method", info.FullMethod),
					zap.Any("panic", r),
					zap.Stack("stack"))
				err = status.Error(codes.Internal, "internal error")
			}
		}()

		return handler(ctx, req)
	}
}

// LoggingInterceptor пишет строку на каждый вызов.
func LoggingInterceptor(log *zap.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler) (any, error) {

		start := time.Now()
		resp, err := handler(ctx, req)
		code := status.Code(err)

		fields := []zap.Field{
			zap.String("method", info.FullMethod),
			zap.String("code", code.String()),
			zap.Duration("took", time.Since(start)),
		}

		switch code {
		case codes.OK:
			log.Info("grpc call", fields...)
		case codes.Internal, codes.Unknown, codes.DataLoss:
			// Наша вина — пишем с текстом ошибки.
			log.Error("grpc call", append(fields, zap.Error(err))...)
		default:
			// Клиент прислал что-то не то — это не наша вина
			log.Warn("grpc call", fields...)
		}

		return resp, err
	}
}
