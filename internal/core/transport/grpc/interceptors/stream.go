package core_grpc_interceptors

import (
	"context"
	core_logger "practice/internal/core/logger"
	core_transport "practice/internal/core/transport/limiter"
	"practice/metrics"
	"runtime/debug"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type wrappedServerStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (w *wrappedServerStream) Context() context.Context {
	return w.ctx
}

func wrapStream(ss grpc.ServerStream, ctx context.Context) grpc.ServerStream {
	return &wrappedServerStream{ServerStream: ss, ctx: ctx}
}

type validatingServerStream struct {
	grpc.ServerStream
}

func (w *validatingServerStream) RecvMsg(m any) error {
	if err := w.ServerStream.RecvMsg(m); err != nil {
		return err
	}
	if v, ok := m.(validator); ok {
		if err := v.Validate(); err != nil {
			return status.Errorf(codes.InvalidArgument, "validation err: %v", err)
		}
	}
	return nil
}

func RequestIDStreamServerInterceptor() grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		ctx := attachRequestID(ss.Context())
		return handler(srv, wrapStream(ss, ctx))
	}
}

func LoggerStreamServerInterceptor(log *core_logger.Logger) grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		ctx := attachLogger(ss.Context(), log, info.FullMethod)
		return handler(srv, wrapStream(ss, ctx))
	}
}

func TraceStreamServerInterceptor() grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		logger := core_logger.FromContext(ss.Context())

		before := time.Now()
		logger.Debug(
			">>> incoming gRPC stream",
			zap.Time("time", before.UTC()),
			zap.String("method", info.FullMethod),
		)

		err := handler(srv, ss)

		logger.Debug(
			"<<< done gRPC stream",
			zap.String("status_code", status.Code(err).String()),
			zap.Duration("latency", time.Since(before)),
		)

		return err
	}
}

func PanicStreamServerInterceptor() grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) (err error) {
		logger := core_logger.FromContext(ss.Context())
		defer func() {
			if p := recover(); p != nil {
				logger.Error(
					"during handle gRPC stream got unexpected panic",
					zap.Any("panic", p),
					zap.String("stack", string(debug.Stack())),
				)
				err = status.Errorf(codes.Internal, "internal server error")
			}
		}()

		return handler(srv, ss)
	}
}

func AuthStreamServerInterceptor(secret string, appID int) grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		ctx, err := authenticate(ss.Context(), secret, appID)
		if err != nil {
			return err
		}
		return handler(srv, wrapStream(ss, ctx))
	}
}

func ValidationStreamServerInterceptor() grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		return handler(srv, &validatingServerStream{ServerStream: ss})
	}
}

func RateLimitStreamServerInterceptor(il *core_transport.IPLimiter) grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		if err := checkRateLimit(ss.Context(), il); err != nil {
			return err
		}
		return handler(srv, ss)
	}
}

func MetricsStreamServerInterceptor() grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		start := time.Now()

		metrics.IncGRPCInFlight()
		defer metrics.DecGRPCInFlight()

		err := handler(srv, ss)

		duration := time.Since(start).Seconds()
		stCode := status.Code(err)

		metrics.IncGRPCRequests(info.FullMethod, stCode.String())
		metrics.ObserveGRPCDuration(info.FullMethod, duration)

		return err
	}
}
