package validation

import (
	"context"
	"log/slog"

	protovalidate "buf.build/go/protovalidate"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ValidationInterceptor - gRPC unary interceptor for proto message validation
// Uses buf.build/go/protovalidate library for validation
type ValidationInterceptor struct {
	log       *slog.Logger
	validator *protovalidate.Validator
}

// NewValidationInterceptor creates a new validation interceptor
// Creates validator with default options (validates protobuf messages with annotations)
func NewValidationInterceptor(log *slog.Logger) *ValidationInterceptor {
	return &ValidationInterceptor{
		log:       log,
		validator: protovalidate.New(),
	}
}

// NewValidationInterceptorWithOptions creates validator with custom options
func NewValidationInterceptorWithOptions(log *slog.Logger, opts ...protovalidate.Option) *ValidationInterceptor {
	options := protovalidate.NewOptions()
	for _, opt := range opts {
		opt(options)
	}
	validator := protovalidate.New(options)
	return &ValidationInterceptor{
		log:       log,
		validator: validator,
	}
}

// Intercept - implements grpc.UnaryServerInterceptor
func (vi *ValidationInterceptor) Intercept(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	// Validate proto message using buf.build/go/protovalidate
	// req - protobuf message from gRPC client
	// Validation rules (pattern, min_length, required) in .proto

	err := vi.validator.Validate(context.Background(), req)
	if err != nil {
		slog.Error("validation failed",
			slog.String("method", info.FullMethod),
			slog.Any("error", err),
		)
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	// Execute handler (business logic)
	resp, err := handler(ctx, req)
	if err != nil {
		slog.Error("handler error",
			slog.String("method", info.FullMethod),
			slog.Any("error", err),
		)
		return nil, err
	}

	slog.Info("request validated",
		slog.String("method", info.FullMethod),
	)

	return resp, nil
}

// Option - функциональный тип для настройки валидатора
type Option func(*protovalidate.Options)

// WithSkipNull пропускает валидацию полей с null значением
func WithSkipNull() Option {
	return func(o *protovalidate.Options) {
		o.SkipNull = true
	}
}

// WithSkipUndefined пропускает валидацию undefined полей
func WithSkipUndefined() Option {
	return func(o *protovalidate.Options) {
		o.SkipUndefined = true
	}
}

// WithMessage кастомное сообщение об ошибке при валидации
func WithMessage(message string) Option {
	return func(o *protovalidate.Options) {
		o.Message = message
	}
}
