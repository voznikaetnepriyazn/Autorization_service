package interceptor

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/voznikaetnepriyazn/Autorization_service/internal/interceptor/limiter"
	validation "github.com/voznikaetnepriyazn/Autorization_service/internal/interceptor/validate"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// AuthInfo - extracted authentication information from context
type AuthInfo struct {
	UserID        uuid.UUID
	Email         string
	Role          string
	IsAdmin       bool
	Authenticated bool
}

// AuthInterceptor - gRPC unary interceptor for authentication and validation
type AuthInterceptor struct {
	log         *slog.Logger
	rateLimiter *limiter.RateLimiter
	validation  *validation.ValidationInterceptor
	jwtSecret   string
}

// NewAuthInterceptor creates a new auth interceptor with rate limiting and validation
func NewAuthInterceptor(log *slog.Logger, jwtSecret string, rps float64, burst int) *AuthInterceptor {
	return &AuthInterceptor{
		log:         log,
		jwtSecret:   jwtSecret,
		rateLimiter: limiter.NewRateLimiter(rps, burst),
		validation:  validation.NewValidationInterceptor(log),
	}
}

// Intercept - implements grpc.UnaryServerInterceptor
func (ai *AuthInterceptor) Intercept(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	// 1. Rate limiting check
	if !ai.rateLimiter.Allow() {
		return nil, status.Error(codes.ResourceExhausted, "rate limit exceeded")
	}

	// 2. Extract authentication from metadata
	authInfo, err := ai.extractAuth(ctx)
	if err != nil {
		ai.log.Warn("auth extraction failed",
			slog.String("method", info.FullMethod),
			slog.Any("error", err),
		)
		// Continue without auth - handler will do its own validation
	} else {
		ai.log.Info("auth extracted",
			slog.String("method", info.FullMethod),
			slog.String("email", authInfo.Email),
		)
		// Attach auth info to context for handler use
		ctx = context.WithValue(ctx, "auth_info", authInfo)
	}

	// 3. Proto validation
	resp, err := ai.validation.Intercept(ctx, req, info, handler)
	if err != nil {
		return nil, err
	}

	// 4. Post-processing
	startTime := ctx.Value("start_time").(time.Time)
	duration := time.Since(startTime)
	ai.log.Info("request completed",
		slog.String("method", info.FullMethod),
		slog.Duration("duration", duration),
	)

	return resp, nil
}

// extractAuth extracts JWT and user info from gRPC metadata
func (ai *AuthInterceptor) extractAuth(ctx context.Context) (AuthInfo, error) {
	info := AuthInfo{}

	// Get metadata from context
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return info, fmt.Errorf("no metadata found")
	}

	// Extract authorization header
	authHeader := md.Get("authorization")
	if len(authHeader) == 0 {
		return info, fmt.Errorf("no authorization header")
	}

	// Parse Bearer token
	tokenString := authHeader[0]
	if strings.HasPrefix(tokenString, "Bearer ") {
		tokenString = strings.TrimPrefix(tokenString, "Bearer ")
	} else {
		return info, fmt.Errorf("invalid authorization format: expected Bearer token")
	}

	// Validate JWT
	claims, err := validateJWT(tokenString, ai.jwtSecret)
	if err != nil {
		return info, fmt.Errorf("jwt validation failed: %w", err)
	}

	// Extract user info from claims
	userID, ok := claims["user_id"].(string)
	if !ok {
		return info, fmt.Errorf("invalid user_id in token")
	}

	email, ok := claims["email"].(string)
	if !ok {
		return info, fmt.Errorf("invalid email in token")
	}

	role, ok := claims["role"].(string)
	if !ok {
		role = "buyer" // default role
	}

	usId, err := uuid.Parse(userID)
	if err != nil {
		return AuthInfo{}, err
	}

	info = AuthInfo{
		UserID:        usId,
		Email:         email,
		Role:          role,
		Authenticated: true,
	}

	if role == "admin" {
		info.IsAdmin = true
	}

	return info, nil
}

// validateJWT validates a JWT token and returns claims
func validateJWT(tokenString, secret string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// Validate signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Method)
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, fmt.Errorf("failed to parse claims")
	}

	return claims, nil
}

// AdminInterceptor - interceptor that checks admin role
type AdminInterceptor struct {
	log *slog.Logger
}

// NewAdminInterceptor creates a new admin check interceptor
func NewAdminInterceptor(log *slog.Logger) *AdminInterceptor {
	return &AdminInterceptor{log: log}
}

// Intercept - implements grpc.UnaryServerInterceptor
func (ai *AdminInterceptor) Intercept(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	// Check if user is admin from context
	authInfo, ok := ctx.Value("auth_info").(AuthInfo)
	if !ok {
		return nil, status.Errorf(codes.Unauthenticated, "no authentication info in context")
	}

	if !authInfo.IsAdmin {
		return nil, status.Errorf(codes.PermissionDenied, "admin access required")
	}

	ai.log.Info("admin access granted",
		slog.String("method", info.FullMethod),
		slog.Any("user_id", authInfo.UserID),
	)

	return handler(ctx, req)
}

// Chain - chains multiple interceptors
func Chain(interceptors ...grpc.UnaryServerInterceptor) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		// Apply interceptors in reverse order (outermost first = last in list)
		for i := len(interceptors) - 1; i >= 0; i-- {
			resp, err := interceptors[i](ctx, req, info, handler)
			if err != nil {
				return nil, err
			}
			// If interceptor returned a non-nil response, use it and stop chaining
			if resp != nil {
				return resp, nil
			}
			// Otherwise continue to next interceptor with same ctx/req
		}
		// No interceptor short-circuited, call original handler
		return handler(ctx, req)
	}
}
