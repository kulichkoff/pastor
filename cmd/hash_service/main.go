package main

import (
	"context"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"

	pb "github.com/kulichkoff/pastor/gen/hashsvc/v1"
	"github.com/kulichkoff/pastor/internal/hashsvc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	slog.Info("Initializing hash pool")
	slugPool := hashsvc.NewSlugPool(ctx, 50000)

	port := ":50051"
	slog.Info("Starting TCP listener", "port", port)
	listener, err := net.Listen("tcp", port)
	if err != nil {
		slog.Error("Failed to listen on port %s: %v", "port", port, "err", err)
	}

	slog.Info("Initializing gRPC server")
	grpcServer := grpc.NewServer()
	serverImpl := hashsvc.NewHashServer(slugPool)
	pb.RegisterHashServiceServer(grpcServer, serverImpl)

	slog.Info("Initializing gRPC health")
	healthSrv := health.NewServer()
	grpc_health_v1.RegisterHealthServer(grpcServer, healthSrv)
	healthSrv.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)

	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
		<-sigChan

		slog.Info("Shutdown signal received. Stopping gRPC server gracefully...")
		cancel()                  // Tells SlugPool background workers to exit safely
		grpcServer.GracefulStop() // Finishes ongoing API calls, then halts
	}()

	slog.Info("Hash Service started", "port", port)
	if err := grpcServer.Serve(listener); err != nil {
		slog.Error("gRPC serve failed", "err", err)
	}
}
