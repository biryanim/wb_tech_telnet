package connection

import (
	"bytes"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDialWithTimeout_Success(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer listener.Close()

	address := listener.Addr().String()

	go func() {
		conn, _ := listener.Accept()
		if conn != nil {
			defer conn.Close()
		}
	}()

	conn, err := DialWithTimeout(address, 5*time.Second)
	defer conn.Close()

	require.NoError(t, err)
	assert.NotNil(t, conn)
}

func TestDialWithTimeout_Timeout(t *testing.T) {
	conn, err := DialWithTimeout("192.0.2.1:9999", 1*time.Second)

	require.Error(t, err)
	assert.Nil(t, conn)

}

func TestDialWithTimeout_ZeroTimeout(t *testing.T) {
	conn, err := DialWithTimeout("192.0.2.1:9999", 0)

	require.Error(t, err)
	assert.Nil(t, conn)
}

func TestDialWithTimeout_NegativeTimeout(t *testing.T) {
	conn, err := DialWithTimeout("192.0.2.1:9999", -1*time.Second)

	require.Error(t, err)
	assert.Nil(t, conn)
}

func TestDialWithTimeout_InvalidAddress(t *testing.T) {
	conn, err := DialWithTimeout("invalid:address:format", 1*time.Second)

	require.Error(t, err)
	assert.Nil(t, conn)
}

func TestHandle_ServerClosesImmediately(t *testing.T) {
	server, client := net.Pipe()
	input := bytes.NewBufferString("test\n")
	output := &bytes.Buffer{}

	server.Close()

	err := Handle(client, input, output)

	if err != nil {
		errStr := strings.ToLower(err.Error())
		assert.True(t,
			strings.Contains(errStr, "eof") ||
				strings.Contains(errStr, "closed") ||
				strings.Contains(errStr, "broken pipe"),
			"Should handle closed connection")
	}
}

func TestHandle_EmptyInput(t *testing.T) {
	server, client := net.Pipe()
	defer server.Close()

	input := bytes.NewBufferString("")
	output := &bytes.Buffer{}

	go func() {
		buf := make([]byte, 1024)
		server.Read(buf)
	}()

	done := make(chan error, 1)
	go func() {
		done <- Handle(client, input, output)
	}()

	select {
	case err := <-done:
		if err != nil && err != io.EOF {
			assert.Fail(t, "Unexpected error", err.Error())
		}
	case <-time.After(2 * time.Second):
		assert.Fail(t, "Handle did not complete in time")
	}
}

func TestHandle_LargeData(t *testing.T) {
	server, client := net.Pipe()
	defer server.Close()
	defer client.Close()

	largeData := strings.Repeat("A", 1024*1024)
	input := bytes.NewBufferString(largeData)
	output := &bytes.Buffer{}

	go func() {
		io.Copy(server, server)
	}()

	done := make(chan error, 1)
	go func() {
		done <- Handle(client, input, output)
	}()

	time.Sleep(500 * time.Millisecond)
	client.Close()

	select {
	case <-done:
		assert.Greater(t, output.Len(), 0)
	case <-time.After(3 * time.Second):
		assert.Fail(t, "Handle did not complete in time")
	}
}
