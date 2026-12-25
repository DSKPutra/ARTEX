package notify

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"
)

// Implicit TLS must honour ctx like the plaintext path does: a cancelled
// delivery returns at once instead of waiting out the dial timeout on a
// peer that accepts the connection and then says nothing.
func TestEmailDialImplicitTLSHonoursCancelledContext(t *testing.T) {
	t.Setenv(AllowLocalTargetsEnv, "1")
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		var held []net.Conn
		defer func() {
			for _, conn := range held {
				conn.Close()
			}
		}()
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			held = append(held, conn) // hold the connection open, never speak TLS
		}
	}()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	start := time.Now()
	_, err = emailDial(ctx, ln.Addr().String(), "127.0.0.1", true)
	if err == nil {
		t.Fatal("emailDial with a cancelled context succeeded")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Fatalf("cancelled dial took %v; the context was not honoured", elapsed)
	}
}
