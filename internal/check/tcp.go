package check

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"time"
)

type tcpCheck struct {
	host string // hostname or IP address of the service
	port int    // TCP port to connect to
}

func init() {
	Register("tcp_reachable", func(cfg map[string]any) (Check, error) {
		host, _ := cfg["host"].(string)

		if host == "" {
			return nil, fmt.Errorf("tcp_reachable: missing %q", "host")
		}

		portValue, ok := cfg["port"]
		if !ok {
			return nil, fmt.Errorf("tcp_reachable: missing %q", "port")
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
				return nil, fmt.Errorf("tcp_reachable: port must be an integer")
			}
			port = int(v)
		default:
			return nil, fmt.Errorf("tcp_reachable: port must be a number")
		}

		if port < 1 || port > 65535 {
			return nil, fmt.Errorf("tcp_reachable: invalid port %d", port)
		}

		return &tcpCheck{
			host: host,
			port: port,
		}, nil
	})
}

func (t *tcpCheck) Run(ctx context.Context) Result {
	address := net.JoinHostPort(t.host, strconv.Itoa(t.port))

	dialer := net.Dialer{
		Timeout: 5 * time.Second,
	}

	conn, err := dialer.DialContext(ctx, "tcp", address)

	if err != nil {
		return Result{
			Name:    address,
			Status:  Fail,
			Message: fmt.Sprintf("service is unreachable: %v", err),
		}
	}

	defer conn.Close()

	return Result{
		Name:    address,
		Status:  Pass,
		Message: "service is reachable",
	}
}
