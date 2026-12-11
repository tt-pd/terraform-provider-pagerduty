package main

import (
	"context"
	"testing"
)

func TestMuxServer(t *testing.T) {
	server, err := newMuxServer(context.Background())
	if err != nil {
		t.Fatalf("failed to create mux server: %v", err)
	}
	if server == nil {
		t.Fatal("expected a provider server, got nil")
	}
}
