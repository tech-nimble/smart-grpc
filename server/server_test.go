// SPDX-FileCopyrightText: 2025 Nimble Tech
// SPDX-License-Identifier: MIT

package server

import "testing"

func TestNewGRPCServerDefaults(t *testing.T) {
	t.Parallel()

	srv := NewGRPCServer()

	if srv.ServerOption == nil {
		t.Fatal("expected a configured grpc server")
	}

	if srv.port != defaultPort {
		t.Fatalf("expected default port %q, got %q", defaultPort, srv.port)
	}
}

func TestNewGRPCServerWithPort(t *testing.T) {
	t.Parallel()

	srv := NewGRPCServer(WithPort(":6000"))
	if srv.port != ":6000" {
		t.Fatalf("expected port :6000, got %q", srv.port)
	}

	// A later default construction must not inherit the previous port.
	if other := NewGRPCServer(); other.port != defaultPort {
		t.Fatalf("constructors share state: got %q", other.port)
	}
}
