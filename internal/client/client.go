package client

import (
	"fmt"
	"net"
	"os"
	"time"

	"github.com/wb_tech_telnet/internal/connection"
)

// Client represents a telnet client for connecting to a TCP server
type Client struct {
	host    string
	port    string
	timeout time.Duration
}

// New create *Client
func New(host, port string, timeout time.Duration) *Client {
	return &Client{
		host:    host,
		port:    port,
		timeout: timeout,
	}
}

// Run launches a telnet client, establishes a connection, and processes bidirectional data exchange.
func (c *Client) Run() error {
	address := net.JoinHostPort(c.host, c.port)

	fmt.Printf("Connecting to %s\n", address)
	conn, err := connection.DialWithTimeout(address, c.timeout)
	if err != nil {
		return fmt.Errorf("failed to connect to %s: %w", address, err)
	}
	defer conn.Close()

	fmt.Printf("Connected to %s\n", address)

	if err = connection.Handle(conn, os.Stdin, os.Stdout); err != nil {
		return fmt.Errorf("failed to handle connection: %w", err)
	}

	fmt.Printf("Connection closed\n")

	return nil
}
