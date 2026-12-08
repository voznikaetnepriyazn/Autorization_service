package limiter

import (
	"context"
	"log/slog"
	"time"

	"golang.org/x/time/rate"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// RateLimiter manages request rate limiting using token bucket algorithm
type RateLimiter struct {
	limiter  *rate.Limit
	burst    int
	lastTime time.Time
}

// NewRateLimiter creates a new rate limiter with given requests per second and burst size
func NewRateLimiter(rps float64, burst int) *RateLimiter {
	return &RateLimiter{
		limiter:  rate.New(rps),
		burst:    burst,
		lastTime: time.Now(),
	}
}

// Allow checks if a request is allowed based on rate limits
func (rl *RateLimiter) Allow() bool {
	now := time.Now()
	elapsed := now.Sub(rl.lastTime)

	// If enough time has passed, reset tokens
	if elapsed >= time.Second {
		rl.limiter = rate.New(rps) // Reset limiter
		rl.lastTime = now
	}

	// Try to acquire a token
	if err := rl.limiter.WaitN(context.TODO(), 1); err != nil {
		return false
	}

	rl.lastTime = time.Now()
	return true
}

// ServerInterceptor creates a gRPC unary server interceptor with rate limiting
func ServerInterceptor(rps float64, burst int) grpc.UnaryServerInterceptor {
	limiter := NewRateLimiter(rps, burst)

	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		// Check rate limit
		if !limiter.Allow() {
			return nil, status.Error(codes.ResourceExhausted, "rate limit exceeded")
		}

		// Execute handler
		resp, err := handler(ctx, req)
		if err != nil {
			slog.Error("handler error", "method", info.FullMethod, "error", err)
			return nil, err
		}

		return resp, nil
	}
}

// TokenBucket - alternative rate limiter implementation
type TokenBucket struct {
	capacity   int
	refillRate time.Duration
	tokens     int
	lastRefill time.Time
}

// NewTokenBucket creates a token bucket with given capacity and refill rate
func NewTokenBucket(capacity int, refillRate time.Duration) *TokenBucket {
	return &TokenBucket{
		capacity:   capacity,
		refillRate: refillRate,
		tokens:     capacity,
		lastRefill: time.Now(),
	}
}

// Allow attempts to consume a token from the bucket
func (tb *TokenBucket) Allow() bool {
	now := time.Now()
	elapsed := now.Sub(tb.lastRefill)

	// Refill tokens based on elapsed time
	refills := int(elapsed / tb.refillRate)
	tb.tokens = min(tb.capacity, tb.tokens+refills)
	tb.lastRefill = now

	if tb.tokens > 0 {
		tb.tokens--
		return true
	}
	return false
}

// min returns the minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
