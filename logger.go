package main

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintf(os.Stderr, "Usage: logger.go <port>\n", os.Args[0])
		os.Exit(1)
	}
	port := os.Args[1]
	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err.Error())
		os.Exit(1)
	}
	defer listener.Close()
	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %s\n", err.Error())
			continue
		}
		go handleEvent(conn)
	}
}

func handleEvent(conn net.Conn) {
	connect_msg := 1
	defer conn.Close()
	buf := make([]byte, 1024)
	nodeName := ""
	for {
		n, err := conn.Read(buf)
		if err != nil {
			fmt.Printf("%.6f - %s disconnected\n", float64(time.Now().UnixNano())/1e9, nodeName)
			return
		}
		event := string(buf[:n])
		split := strings.Split(event, " ")
		nodeName = split[1]

		if connect_msg == 1 {
			fmt.Printf("%s - %s connected\n", split[0], nodeName)
			connect_msg = 0
		} else {
			eventTimestamp := split[0]
			eventMessage := split[2]
			currentTimeStamp := float64(time.Now().UnixNano()) / 1e9
			fmt.Printf("%s %s %s\n", eventTimestamp, nodeName, eventMessage)
			go logData(eventTimestamp, currentTimeStamp, n, nodeName)
		}
	}
}

// func getCurrentTime() float64 {
// 	currentTime := time.Now()
// 	nanoseconds := currentTime.UnixNano()
// 	seconds := float64(nanoseconds) / 1e9
// 	return seconds
// }

/*
Log output delay and bandwidth of each event line by line to logs/<nodeName>.txt
*/
func logData(input string, output float64, eventBandwidth int, name string) {
	line := input + " " + strconv.FormatFloat(output, 'f', 9, 64) + " " + strconv.FormatInt(int64(eventBandwidth), 10)
	filePath := "logs/output.txt"

	f, err := os.OpenFile(filePath, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		f, err = os.Create(filePath)
		if err != nil {
			fmt.Println(err)
			return
		}
	}

	_, err = fmt.Fprintln(f, line)
	if err != nil {
		fmt.Println(err)
		f.Close()
		return
	}

	err = f.Close()
	if err != nil {
		fmt.Println(err)
		return
	}
}
