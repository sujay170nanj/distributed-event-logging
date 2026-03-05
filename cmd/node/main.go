package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
	"time"
)

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintf(os.Stderr, "Usage: <name> <host> <port>\n", os.Args[0])
		os.Exit(1)
	}

	nodeName := os.Args[1]
	host := os.Args[2]
	port := os.Args[3]

	conn, err := net.Dial("tcp", host+":"+port)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err.Error())
		os.Exit(1)
	}
	defer conn.Close()
	fmt.Fprintf(conn, "%.6f %s", float64(time.Now().UnixNano())/1e9, nodeName)

	scanner := bufio.NewScanner(os.Stdin)
	for {
		if !scanner.Scan() {
			break
		}
		input := scanner.Text()
		split_message := strings.Split(input, " ")
		timestamp := split_message[0]
		message := split_message[1]

		fmt.Fprintf(conn, "%s %s %s", timestamp, nodeName, message)
	}
}
