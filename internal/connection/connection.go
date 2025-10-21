package connection

import (
	"context"
	"io"
	"net"
	"time"
)

// DialWithTimeout establishes a TCP connection with the specified address and timeout
func DialWithTimeout(address string, timeout time.Duration) (net.Conn, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	var dial net.Dialer
	conn, err := dial.DialContext(ctx, "tcp", address)
	if err != nil {
		return nil, err
	}

	return conn, nil
}

// Handle handles bidirectional data exchange between the connection and I/O streams
func Handle(conn net.Conn, input io.Reader, output io.Writer) error {
	done := make(chan error, 2)

	go func() {
		_, err := io.Copy(output, conn)
		done <- err
	}()

	go func() {
		_, err := io.Copy(conn, input)
		done <- err
	}()

	err := <-done

	conn.Close()

	<-done

	return err
}
