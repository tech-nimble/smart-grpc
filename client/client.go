// SPDX-FileCopyrightText: 2025 Nimble Tech
// SPDX-License-Identifier: MIT

// Package client builds a gRPC client connection with timeout, retry and
// tracing interceptors.
package client

import (
	"time"

	grpcMiddleware "github.com/grpc-ecosystem/go-grpc-middleware"
	grpcRetry "github.com/grpc-ecosystem/go-grpc-middleware/retry"
	grpcOpenTracing "github.com/grpc-ecosystem/go-grpc-middleware/tracing/opentracing"
	grpcTimeout "github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/timeout"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const (
	defaultAddr    = "127.0.0.1:5000"
	defaultTimeOut = time.Millisecond * 300
)

// GRPCClient configures a gRPC client connection.
type GRPCClient struct {
	address string

	openTracing   bool
	openTelemetry bool
	retry         bool
	timeout       time.Duration
}

var defaultGRPCClient = GRPCClient{
	address:       defaultAddr,
	openTracing:   true,
	openTelemetry: true,
	retry:         true,
	timeout:       defaultTimeOut,
}

// NewGRPCClient builds a gRPC client connection from the given options.
func NewGRPCClient(options ...func(*GRPCClient)) (*grpc.ClientConn, error) {
	cfg := defaultGRPCClient
	client := &cfg
	for _, o := range options {
		o(client)
	}

	dialOpts := []grpc.DialOption{
		grpc.WithUnaryInterceptor(
			grpcMiddleware.ChainUnaryClient(
				client.getInterceptors()...,
			)),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	}

	if client.openTelemetry {
		dialOpts = append(dialOpts, grpc.WithStatsHandler(otelgrpc.NewClientHandler()))
	}

	return grpc.NewClient(client.address, dialOpts...)
}

func (client *GRPCClient) getInterceptors() []grpc.UnaryClientInterceptor {
	var interceptors []grpc.UnaryClientInterceptor

	interceptors = append(interceptors, grpcTimeout.UnaryClientInterceptor(client.timeout))

	if client.openTracing {
		interceptors = append(interceptors, grpcOpenTracing.UnaryClientInterceptor())
	}

	if client.retry {
		interceptors = append(interceptors, grpcRetry.UnaryClientInterceptor())
	}

	return interceptors
}

// WithAddress sets the address the client dials.
func WithAddress(host string) func(client *GRPCClient) {
	return func(g *GRPCClient) {
		g.address = host
	}
}

// WithOpenTracing enables OpenTracing interceptors.
func WithOpenTracing() func(*GRPCClient) {
	return func(g *GRPCClient) {
		g.openTracing = true
	}
}

// WithOpenTelemetry enables OpenTelemetry instrumentation.
func WithOpenTelemetry() func(*GRPCClient) {
	return func(g *GRPCClient) {
		g.openTelemetry = true
	}
}

// WithRetry enables automatic request retries.
func WithRetry() func(client *GRPCClient) {
	return func(g *GRPCClient) {
		g.retry = true
	}
}

// WithTimeOut sets the per-request timeout.
func WithTimeOut(t time.Duration) func(client *GRPCClient) {
	return func(g *GRPCClient) {
		g.timeout = t
	}
}
