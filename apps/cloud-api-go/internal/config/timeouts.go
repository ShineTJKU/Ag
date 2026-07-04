package config

import "time"

const (
	// DefaultHTTPClientTimeout is the default timeout for Outbound HTTP calls.
	DefaultHTTPClientTimeout = 30 * time.Second

	// DefaultBesuRPCTimeout is the timeout for Besu RPC calls.
	DefaultBesuRPCTimeout = 60 * time.Second

	// DefaultGatewayTimeout is the timeout for Gateway-to-Cloud calls.
	DefaultGatewayTimeout = 15 * time.Second

	// DefaultSimulatorTimeout is the timeout for Gateway-to-Simulator calls.
	DefaultSimulatorTimeout = 10 * time.Second

	// MaxRetryAttempts is the maximum number of Besu RPC retries.
	MaxRetryAttempts = 3

	// PendingReceiptTimeout is how long to wait for a receipt before marking timeout.
	PendingReceiptTimeout = 1 * time.Hour
)
