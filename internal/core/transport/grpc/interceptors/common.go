package core_grpc_interceptors

import (
	"context"
	"errors"
	core_logger "practice/internal/core/logger"
	core_auth "practice/internal/core/transport/auth"
	core_transport "practice/internal/core/transport/limiter"
	"practice/metrics"
	"runtime/debug"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const requestIDHeader = "x-request-id"

type contextKey string

const requestIDCtxKey contextKey = "request_id"

func SetRequestIDToContext(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, requestIDCtxKey, requestID)
}

func RequestIDFromContext(ctx context.Context) string {
	if id, ok := ctx.Value(requestIDCtxKey).(string); ok {
		return id
	}
	return ""
}

func RequestIDUnaryServerInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		ctx = attachRequestID(ctx)
		return handler(ctx, req)
	}
}

func LoggerUnaryServerInterceptor(log *core_logger.Logger) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		ctx = attachLogger(ctx, log, info.FullMethod)

		return handler(ctx, req)
	}
}

func TraceUnaryServerInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		logger := core_logger.FromContext(ctx)

		before := time.Now()
		logger.Debug(
			">>> incoming gRPC request",
			zap.Time("time", before.UTC()),
			zap.String("method", info.FullMethod),
		)
		res, err := handler(ctx, req)

		logger.Debug(
			"<<< done gRPC request",
			zap.String("status_code", status.Code(err).String()),
			zap.Duration("latency", time.Since(before.UTC())),
		)

		return res, err
	}
}

func PanicUnaryServerInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		logger := core_logger.FromContext(ctx)
		defer func() {
			if p := recover(); p != nil {
				logger.Error(
					"during handle gRPC request got unexpected panic",
					zap.Any("panic", p),
					zap.String("stack", string(debug.Stack())),
				)

				err = status.Errorf(codes.Internal, "internal server error")
			}
		}()

		return handler(ctx, req)
	}
}

func AuthUnaryServerInterceptor(secret string, appID int) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		ctx, err = authenticate(ctx, secret, appID)
		if err != nil {
			return nil, err
		}
		return handler(ctx, req)
	}
}

func handleAuthError(err error) error {
	var authError error
	switch {
	case errors.Is(err, core_auth.ErrWrongApp):
		authError = status.Errorf(codes.PermissionDenied, "incorrect token")
	case errors.Is(err, core_auth.ErrInvalidToken):
		authError = status.Errorf(codes.Unauthenticated, "incorrect token")
	default:
		return err
	}
	return authError
}

type validator interface {
	Validate() error
}

func ValidationUnaryServerInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		if v, ok := req.(validator); ok {
			if err := v.Validate(); err != nil {
				return nil, status.Errorf(codes.InvalidArgument, "validation err: %v", err)
			}
		}

		return handler(ctx, req)
	}
}

func RateLimitUnaryServerInterceptor(il *core_transport.IPLimiter) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		if err := checkRateLimit(ctx, il); err != nil {
			return nil, err
		}
		return handler(ctx, req)
	}
}

func MetricsUnaryServerInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		start := time.Now()

		metrics.IncGRPCInFlight()
		defer metrics.DecGRPCInFlight()

		res, err := handler(ctx, req)

		duration := time.Since(start).Seconds()

		metrics.IncGRPCRequests(info.FullMethod, status.Code(err).String())
		metrics.ObserveGRPCDuration(info.FullMethod, duration)

		return res, err
	}
}
