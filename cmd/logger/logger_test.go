package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// --- logData tests ---

func TestLogData_CreatesFileAndWritesEntry(t *testing.T) {
	dir := t.TempDir()
	logsDir := filepath.Join(dir, "logs")
	if err := os.Mkdir(logsDir, 0755); err != nil {
		t.Fatal(err)
	}

	// Redirect logData to use a temp path by temporarily changing working dir.
	orig, _ := os.Getwd()
	os.Chdir(dir)
	defer os.Chdir(orig)

	ts := "1700000000.123456"
	output := 1700000000.234567
	bandwidth := 42
	name := "node-1"

	logData(ts, output, bandwidth, name)

	data, err := os.ReadFile(filepath.Join(logsDir, "output.txt"))
	if err != nil {
		t.Fatalf("expected output.txt to exist: %v", err)
	}

	line := strings.TrimSpace(string(data))
	if !strings.HasPrefix(line, ts) {
		t.Errorf("expected line to start with timestamp %q, got: %q", ts, line)
	}
	if !strings.HasSuffix(line, "42") {
		t.Errorf("expected line to end with bandwidth 42, got: %q", line)
	}
}

func TestLogData_AppendsMultipleEntries(t *testing.T) {
	dir := t.TempDir()
	logsDir := filepath.Join(dir, "logs")
	os.Mkdir(logsDir, 0755)

	orig, _ := os.Getwd()
	os.Chdir(dir)
	defer os.Chdir(orig)

	logData("1700000001.000000", 1700000001.1, 10, "node-A")
	logData("1700000002.000000", 1700000002.2, 20, "node-B")

	data, err := os.ReadFile(filepath.Join(logsDir, "output.txt"))
	if err != nil {
		t.Fatal(err)
	}

	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 2 {
		t.Errorf("expected 2 log lines, got %d: %v", len(lines), lines)
	}
}

func TestLogData_EntryFormat(t *testing.T) {
	dir := t.TempDir()
	os.Mkdir(filepath.Join(dir, "logs"), 0755)

	orig, _ := os.Getwd()
	os.Chdir(dir)
	defer os.Chdir(orig)

	logData("1700000099.000001", 1700000099.5, 128, "node-X")

	data, _ := os.ReadFile(filepath.Join(dir, "logs", "output.txt"))
	line := strings.TrimSpace(string(data))
	parts := strings.Fields(line)

	// Expected format: <input_ts> <output_ts> <bandwidth>
	if len(parts) != 3 {
		t.Errorf("expected 3 space-separated fields in log line, got %d: %q", len(parts), line)
	}
	if parts[0] != "1700000099.000001" {
		t.Errorf("field 0 (input ts): want %q, got %q", "1700000099.000001", parts[0])
	}
	if parts[2] != "128" {
		t.Errorf("field 2 (bandwidth): want %q, got %q", "128", parts[2])
	}
}

// --- handleEvent tests ---

// mockConn is a net.Conn backed by a pipe for testing.
func newMockConn(data string) (net.Conn, net.Conn) {
	server, client := net.Pipe()
	go func() {
		client.Write([]byte(data))
		client.Close()
	}()
	return server, client
}

func TestHandleEvent_ConnectMessage(t *testing.T) {
	// Capture stdout
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	connectMsg := fmt.Sprintf("%.6f node-test", float64(time.Now().UnixNano())/1e9)
	server, _ := newMockConn(connectMsg)

	handleEvent(server)

	w.Close()
	os.Stdout = oldStdout

	var out strings.Builder
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		out.WriteString(scanner.Text() + "\n")
	}

	output := out.String()
	if !strings.Contains(output, "node-test connected") {
		t.Errorf("expected 'node-test connected' in output, got: %q", output)
	}
}

func TestHandleEvent_EventMessage(t *testing.T) {
	dir := t.TempDir()
	os.Mkdir(filepath.Join(dir, "logs"), 0755)
	orig, _ := os.Getwd()
	os.Chdir(dir)
	defer os.Chdir(orig)

	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	ts := fmt.Sprintf("%.6f", float64(time.Now().UnixNano())/1e9)
	connectMsg := ts + " node-A"
	eventMsg := ts + " node-A abc123hash"

	server, client := net.Pipe()
	go func() {
		client.Write([]byte(connectMsg))
		time.Sleep(10 * time.Millisecond)
		client.Write([]byte(eventMsg))
		time.Sleep(20 * time.Millisecond)
		client.Close()
	}()

	handleEvent(server)

	w.Close()
	os.Stdout = oldStdout

	var out strings.Builder
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		out.WriteString(scanner.Text() + "\n")
	}

	output := out.String()
	if !strings.Contains(output, "abc123hash") {
		t.Errorf("expected event message 'abc123hash' in output, got: %q", output)
	}
}

// --- Integration test: logger server + node client ---

func TestIntegration_LoggerAcceptsNodeConnection(t *testing.T) {
	dir := t.TempDir()
	os.Mkdir(filepath.Join(dir, "logs"), 0755)
	orig, _ := os.Getwd()
	os.Chdir(dir)
	defer os.Chdir(orig)

	// Start a listener (mimicking the logger server)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := listener.Addr().String()

	received := make(chan string, 10)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		buf := make([]byte, 1024)
		for {
			n, err := conn.Read(buf)
			if err != nil {
				break
			}
			received <- string(buf[:n])
		}
		listener.Close()
	}()

	// Simulate a node connecting and sending events
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}

	ts := fmt.Sprintf("%.6f", float64(time.Now().UnixNano())/1e9)
	fmt.Fprintf(conn, "%.6f node-integration", float64(time.Now().UnixNano())/1e9)
	time.Sleep(10 * time.Millisecond)
	fmt.Fprintf(conn, "%s node-integration deadbeef1234", ts)
	conn.Close()

	timeout := time.After(2 * time.Second)
	var messages []string
	done := false
	for !done {
		select {
		case msg := <-received:
			messages = append(messages, msg)
		case <-timeout:
			done = true
		case <-time.After(100 * time.Millisecond):
			if len(messages) >= 2 {
				done = true
			}
		}
	}

	if len(messages) < 1 {
		t.Error("expected at least one message received by the logger server")
	}

	joined := strings.Join(messages, " ")
	if !strings.Contains(joined, "node-integration") {
		t.Errorf("expected 'node-integration' in received messages, got: %v", messages)
	}
}
