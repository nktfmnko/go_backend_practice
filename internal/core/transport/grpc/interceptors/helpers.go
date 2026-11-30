package core_grpc_interceptors

import (
	"context"
	"net"
	core_logger "practice/internal/core/logger"
	core_auth "practice/internal/core/transport/auth"
	core_transport "practice/internal/core/transport/limiter"
	"strings"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
)

func attachRequestID(ctx context.Context) context.Context {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		md = metadata.New(nil)
	}

	var requestID string
	if ids := md.Get(requestIDHeader); len(ids) > 0 && ids[0] != "" {
		requestID = ids[0]
	} else {
		requestID = uuid.NewString()
	}

	_ = grpc.SetHeader(ctx, metadata.Pairs(requestIDHeader, requestID))
	return SetRequestIDToContext(ctx, requestID)
}

func attachLogger(ctx context.Context, log *core_logger.Logger, fullMethod string) context.Context {
	l := log.With(
		zap.String("request_id", RequestIDFromContext(ctx)),
		zap.String("grpc_method", fullMethod),
	)
	return core_logger.ToContext(ctx, l)
}

func authenticate(ctx context.Context, secret string, appID int) (context.Context, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok || len(md.Get("authorization")) == 0 {
		return nil, status.Errorf(codes.Unauthenticated, "metadata not found")
	}

	authHeader := md.Get("authorization")
	tokenStr := strings.TrimPrefix(authHeader[0], "Bearer ")
	if tokenStr == authHeader[0] || tokenStr == "" {
		return nil, status.Errorf(codes.Unauthenticated, "incorrect token")
	}

	claims, err := core_auth.ParseToken(tokenStr, secret, appID)
	if err != nil {
		return nil, handleAuthError(err)
	}

	return core_auth.WithUser(ctx, claims), nil
}

func checkRateLimit(ctx context.Context, il *core_transport.IPLimiter) error {
	p, ok := peer.FromContext(ctx)
	if !ok {
		return status.Errorf(codes.Internal, "failed to get peer info")
	}

	ip, _, err := net.SplitHostPort(p.Addr.String())
	if err != nil {
		ip = p.Addr.String()
	}

	if !il.Get(ip).Allow() {
		return status.Errorf(codes.ResourceExhausted, "too many requests")
	}
	return nil
}
