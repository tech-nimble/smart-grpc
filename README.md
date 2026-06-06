# smart-grpc

[![CI](https://github.com/tech-nimble/smart-grpc/actions/workflows/ci.yml/badge.svg)](https://github.com/tech-nimble/smart-grpc/actions/workflows/ci.yml)

Opinionated gRPC server and client builders for Go, preconfigured with recovery,
Sentry, retry, timeout and OpenTracing/OpenTelemetry interceptors.

## Install

```sh
go get github.com/tech-nimble/smart-grpc
```

## Client

```go
func Initialize() (*grpc.ClientConn, error) {
	return client.NewGRPCClient(
		client.WithAddress("127.0.0.1:5000"),
		client.WithTimeOut(350*time.Millisecond),
	)
}
```

## Server

```go
func InitializeGRPCServer(service *user.Checker) (*server.GRPCServer, error) {
	srv := server.NewGRPCServer(
		server.WithPort(envy.Get("GRPC_ADDR", ":5000")),
	)

	pb.RegisterSegmentServer(srv.ServerOption, handler.NewCheckerHandler(service))

	return srv, nil
}
```

Call `srv.Start()` to listen and `srv.Stop()` for shutdown.

## Options

**Client:** `WithAddress`, `WithTimeOut`, `WithRetry`, `WithOpenTracing`, `WithOpenTelemetry`.

**Server:** `WithPort`, `WithRecovery`, `WithRecoveryHandler`, `WithSentry`, `WithOpenTracing`, `WithOpenTelemetry`.

## License

[MIT](LICENSE) © Nimble Tech
