package client

import (
	"bufio"
	"fmt"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClientRun_Success(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer listener.Close()

	addr := listener.Addr().(*net.TCPAddr)
	host := addr.IP.String()
	port := fmt.Sprintf("%d", addr.Port)

	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		scanner := bufio.NewScanner(conn)
		if scanner.Scan() {
			text := scanner.Text()
			if text == "PING" {
				fmt.Fprintln(conn, "PONG")
			}
		}
	}()

	client := New(host, port, 5*time.Second)

	errChan := make(chan error, 1)
	go func() {
		errChan <- client.Run()
	}()

	time.Sleep(100 * time.Millisecond)

	select {
	case err = <-errChan:
		assert.NoError(t, err)
	case <-time.After(200 * time.Millisecond):
	}
}

func TestClientRun_ConnectionTimeout(t *testing.T) {
	client := New("192.0.2.1", "9999", 1*time.Second)

	err := client.Run()

	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to connect")
}

func TestClientRun_ServerClosesConnection(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer listener.Close()

	addr := listener.Addr().(*net.TCPAddr)
	host := addr.IP.String()
	port := fmt.Sprintf("%d", addr.Port)

	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		conn.Close()
	}()

	client := New(host, port, 5*time.Second)

	err = client.Run()

	if err != nil {
		assert.True(t,
			assert.Contains(t, err.Error(), "EOF") ||
				assert.Contains(t, err.Error(), "connection reset") ||
				assert.Contains(t, err.Error(), "broken pipe"))
	}
}

func TestClientRun_InvalidAddress(t *testing.T) {
	client := New("invalid-host-that-does-not-exist.local", "80", 2*time.Second)
	err := client.Run()

	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to connect")
}

func TestClientRun_InvalidPort(t *testing.T) {
	client := New("localhost", "99999", 1*time.Second)
	err := client.Run()

	require.Error(t, err, "Should return error for invalid port")
}

func TestClientRun_RefusedConnection(t *testing.T) {
	client := New("127.0.0.1", "1", 2*time.Second)

	err := client.Run()

	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to connect")
}
