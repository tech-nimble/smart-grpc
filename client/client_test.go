// SPDX-FileCopyrightText: 2025 Nimble Tech
// SPDX-License-Identifier: MIT

package client

import (
	"testing"
	"time"
)

func TestNewGRPCClient(t *testing.T) {
	t.Parallel()

	conn, err := NewGRPCClient(WithAddress("127.0.0.1:6001"), WithTimeOut(time.Second))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer func() { _ = conn.Close() }()

	if conn.Target() != "127.0.0.1:6001" {
		t.Fatalf("expected target 127.0.0.1:6001, got %q", conn.Target())
	}
}

func TestNewGRPCClientDefaultsAreIsolated(t *testing.T) {
	t.Parallel()

	cfg := defaultGRPCClient
	cfg.timeout = time.Hour

	// Mutating a local copy must not leak into the package default.
	if defaultGRPCClient.timeout == time.Hour {
		t.Fatal("default client config was mutated")
	}
}
