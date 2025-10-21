package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/wb_tech_telnet/internal/client"
)

func main() {
	timeout := flag.Duration("timeout", 10*time.Second, "connection timeout")
	flag.Parse()

	if flag.NArg() < 2 {
		_, err := fmt.Fprintf(os.Stderr, "usage: %s [host] [port]\n", os.Args[0])
		if err != nil {
			panic(err)
		}
		os.Exit(1)
	}

	host := flag.Arg(0)
	port := flag.Arg(1)

	telnetClient := client.New(host, port, *timeout)
	if err := telnetClient.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", err)
	}
}
