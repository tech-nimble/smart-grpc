// SPDX-FileCopyrightText: 2025 Nimble Tech
// SPDX-License-Identifier: MIT

// Package server builds a gRPC server preconfigured with recovery, Sentry and
// tracing interceptors.
package server

import (
	"fmt"
	"log"
	"net"

	grpcMiddleware "github.com/grpc-ecosystem/go-grpc-middleware"
	grpcRecovery "github.com/grpc-ecosystem/go-grpc-middleware/recovery"
	grpcOpenTracing "github.com/grpc-ecosystem/go-grpc-middleware/tracing/opentracing"
	grpcSentry "github.com/johnbellone/grpc-middleware-sentry"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"google.golang.org/grpc"
)

const defaultPort = ":5000"

var (
	defaultRecoveryHandlerFunc grpcRecovery.RecoveryHandlerFunc = func(p any) (err error) {
		return status.Errorf(codes.Unknown, "unknown error: %v", p)
	}
)

// GRPCServer configures a gRPC server.
type GRPCServer struct {
	port            string
	recovery        bool
	recoveryHandler grpcRecovery.RecoveryHandlerFunc
	sentry          bool
	openTracing     bool
	openTelemetry   bool

	ServerOption *grpc.Server
}

var defaultGRPCServer = GRPCServer{
	port:            defaultPort,
	recovery:        true,
	sentry:          true,
	recoveryHandler: defaultRecoveryHandlerFunc,
	openTracing:     true,
	openTelemetry:   true,
}

// NewGRPCServer builds a gRPC server from the given options.
func NewGRPCServer(options ...func(*GRPCServer)) *GRPCServer {
	cfg := defaultGRPCServer
	srv := &cfg
	for _, o := range options {
		o(srv)
	}

	var interceptors []grpc.UnaryServerInterceptor
	var serverOpts []grpc.ServerOption

	if srv.recovery {
		interceptors = append(interceptors, grpcRecovery.UnaryServerInterceptor(grpcRecovery.WithRecoveryHandler(srv.recoveryHandler)))
	}

	if srv.sentry {
		interceptors = append(interceptors, grpcSentry.UnaryServerInterceptor(grpcSentry.WithRepanicOption(true)))
	}

	if srv.openTracing {
		interceptors = append(interceptors, grpcOpenTracing.UnaryServerInterceptor())
	}

	if srv.openTelemetry {
		serverOpts = append(serverOpts, grpc.StatsHandler(otelgrpc.NewServerHandler()))
	}

	serverOpts = append(serverOpts, grpc.UnaryInterceptor(
		grpcMiddleware.ChainUnaryServer(interceptors...),
	))

	grpcServer := grpc.NewServer(serverOpts...)
	srv.ServerOption = grpcServer

	return srv
}

// Start serves on the configured port in a background goroutine.
func (s *GRPCServer) Start() error {
	lis, errListen := net.Listen("tcp", s.port)
	if errListen != nil {
		log.Fatalf("failed to listen: %v", errListen)
		return errListen
	}

	go func() {
		errServer := s.ServerOption.Serve(lis)
		if errServer != nil {
			fmt.Println(errServer)
		}
	}()
	return nil
}

// Stop stops the server.
func (s *GRPCServer) Stop() {
	s.ServerOption.Stop()
}

// WithPort sets the listen port.
func WithPort(port string) func(*GRPCServer) {
	return func(g *GRPCServer) {
		if port != "" {
			g.port = port
		}
	}
}

// WithRecovery enables the panic-recovery interceptor.
func WithRecovery() func(*GRPCServer) {
	return func(g *GRPCServer) {
		g.recovery = true
	}
}

// WithRecoveryHandler sets a custom panic handler.
func WithRecoveryHandler(handler grpcRecovery.RecoveryHandlerFunc) func(*GRPCServer) {
	return func(g *GRPCServer) {
		if handler != nil {
			g.recoveryHandler = handler
		}
	}
}

// WithSentry enables the Sentry interceptor.
func WithSentry() func(*GRPCServer) {
	return func(g *GRPCServer) {
		g.sentry = true
	}
}

// WithOpenTracing enables OpenTracing interceptors.
func WithOpenTracing() func(*GRPCServer) {
	return func(g *GRPCServer) {
		g.openTracing = true
	}
}

// WithOpenTelemetry enables OpenTelemetry instrumentation.
func WithOpenTelemetry() func(*GRPCServer) {
	return func(g *GRPCServer) {
		g.openTelemetry = true
	}
}
