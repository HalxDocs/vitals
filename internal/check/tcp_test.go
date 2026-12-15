package check

import (
	"context"
	"net"
	"testing"
)

func TestTCPCheckReachable(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	port := listener.Addr().(*net.TCPAddr).Port

	c := &tcpCheck{
		host: "127.0.0.1",
		port: port,
	}

	got := c.Run(context.Background())

	if got.Status != Pass {
		t.Errorf("expected Pass, got %v: %s", got.Status, got.Message)
	}
}

func TestTCPCheckUnreachable(t *testing.T) {
	c := &tcpCheck{
		host: "127.0.0.1",
		port: 1,
	}

	got := c.Run(context.Background())

	if got.Status != Fail {
		t.Errorf("expected Fail, got %v", got.Status)
	}
}

func TestTCPCheckFactoryInvalidPort(t *testing.T) {
	_, err := Build("tcp_reachable", map[string]any{
		"host": "localhost",
		"port": 70000,
	})

	if err == nil {
		t.Error("expected invalid port error")
	}
}
