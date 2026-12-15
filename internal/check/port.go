package check

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"time"
)

type portCheck struct {
	host string // hostname or IP address to check
	port int    // TCP port to check
}

func init() {
	Register("port_free", func(cfg map[string]any) (Check, error) {
		portValue, ok := cfg["port"]

		if !ok {
			return nil, fmt.Errorf("port_free: missing %q", "port")
		}

		// Convert the configured port into an integer.
		var port int

		switch v := portValue.(type) {
		case int:
			port = v
		case int64:
			port = int(v)
		case uint64:
			port = int(v)
		case float64:
			if v != float64(int(v)) {
				return nil, fmt.Errorf("port_free: port must be an integer")
			}
			port = int(v)
		default:
			return nil, fmt.Errorf("port_free: port must be a number")
		}

		// TCP ports range from 1 to 65535.
		if port < 1 || port > 65535 {
			return nil, fmt.Errorf("port_free: invalid port %d", port)
		}

		host, _ := cfg["host"].(string)

		if host == "" {
			host = "localhost"
		}

		return &portCheck{
			host: host,
			port: port,
		}, nil
	})
}

func (p *portCheck) Run(ctx context.Context) Result {
	address := net.JoinHostPort(p.host, strconv.Itoa(p.port))

	// Try to establish a TCP connection.
	dialer := net.Dialer{
		Timeout: 2 * time.Second,
	}

	conn, err := dialer.DialContext(ctx, "tcp", address)

	if err != nil {
		// No connection could be established.
		// This usually means the port is free, but could also mean
		// the host is unreachable or the connection was refused.
		return Result{
			Name:    address,
			Status:  Pass,
			Message: "port appears to be free",
		}
	}

	// A successful connection means something is listening.
	conn.Close()

	return Result{
		Name:    address,
		Status:  Fail,
		Message: "port is already in use",
	}
}
