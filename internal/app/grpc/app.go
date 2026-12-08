package grpcapp

import (
	"fmt"
	"log/slog"
	"net"

	"github.com/voznikaetnepriyazn/Autorization_service/internal/interceptor"
	"github.com/voznikaetnepriyazn/Autorization_service/internal/grpc/auth"
	"google.golang.org/grpc"
)

type App struct {
	log          *slog.Logger
	gRPCServer   *grpc.Server
	port         int
	authInterceptor *interceptor.AuthInterceptor
}

func InitApp(log *slog.Logger, authService auth.Auth, port int) *App {
	// Create auth interceptor with rate limiting (10 req/sec, burst 20) and JWT secret
	// Interceptors are located in internal/interceptor folder
	authInterceptor := interceptor.NewAuthInterceptor(log, "your-jwt-secret", 10.0, 20)

	gRPCServer := grpc.NewServer(
		grpc.UnaryInterceptor(authInterceptor.Chain(
			authInterceptor.Intercept,
			// Add more interceptors if needed:
			// interceptor.NewAdminInterceptor(log).Intercept,
		)),
	)

	auth.Register(gRPCServer, authService, "your-jwt-secret")

	return &App{
		log:                  log,
		gRPCServer:          gRPCServer,
		port:                port,
		authInterceptor:     authInterceptor,
	}
}

// GetInterceptor returns the auth interceptor for inspection/metrics
func (a *App) GetInterceptor() *interceptor.AuthInterceptor {
	return a.authInterceptor
}

func (a *App) MustRun() {
	if err := a.Run(); err != nil {
		panic(err)
	}
}

func (a *App) Run() error {
	const op = "grpcapp.Run"

	log := a.log.With(slog.String("operation", op), slog.Int("port", a.port))

	addr := fmt.Sprintf(":%d", a.port)

	l, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	log.Info("starting gRPC server", slog.String("addr", l.Addr().String()))

	if err := a.gRPCServer.Serve(l); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

// graceful shutdown
func (a *App) Stop() {
	const op = "grpcapp stop"

	a.log.With(slog.String("operation", op)).Info("stopping gRPC server", slog.Int("port", a.port))

	a.gRPCServer.GracefulStop()
}

func (a *App) MustRun() {
	if err := a.Run(); err != nil {
		panic(err)
	}
}

func (a *App) Run() error {
	const op = "grpcapp.Run"

	log := a.log.With(slog.String("operation", op), slog.Int("port", a.port))

	addr := fmt.Sprintf(":%d", a.port)

	l, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	log.Info("starting gRPC server", slog.String("addr", l.Addr().String()))

	if err := a.gRPCServer.Serve(l); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

// graceful shutdown
func (a *App) Stop() {
	const op = "grpcapp stop"

	a.log.With(slog.String("operation", op)).
		Info("stopping gRPC server", slog.Int("port", a.port))

	a.gRPCServer.GracefulStop() //прекращение приёма повых запросов и ожидание обработки старых

}
