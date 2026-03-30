package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Ensures gofmt doesn't remove the "net" and "os" imports above (feel free to remove this!)
var _ = net.Listen
var _ = os.Exit
var fileDirectory *string

func parseLine(reader *bufio.Reader) (string, error) {
	line, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

func buildSuccessResponse(body string, contentType string) string {
	statusLine := "HTTP/1.1 200 OK"
	contentTypeHeader := fmt.Sprintf("Content-Type: %s", contentType)
	contentLengthHeader := fmt.Sprintf("Content-Length: %d", len(body))
	response := strings.Join([]string{statusLine, contentTypeHeader, contentLengthHeader, "", body}, "\r\n")
	return response
}

func handleConnection(conn net.Conn) {
	// deferring will run this whenever the function finishes
	defer conn.Close()

	reader := bufio.NewReader(conn)
	closeConnection := false

	for {

		if closeConnection {
			return
		}

		requestLine, err := parseLine(reader)
		if err != nil {
			fmt.Println("Error parsing request line: ", err.Error())
			return
		}

		split := strings.SplitN(requestLine, " ", 3)
		method, target, version := split[0], split[1], split[2]
		fmt.Println(method, target, version)

		headerMap := make(map[string]string)
		for {
			headerLine, err := parseLine(reader)
			if err != nil {
				fmt.Println("error parsing header line", err.Error())
				return
			}

			if headerLine == "" {
				break
			}

			split := strings.SplitN(headerLine, ":", 2)
			headerMap[split[0]] = strings.TrimSpace(split[1])
		}

		if headerMap["Connection"] == "close" {
			closeConnection = true	
		}

		// echo endpoint
		if strings.HasPrefix(target, "/echo/") {
			echoString := strings.TrimPrefix(target, "/echo/")
			response := buildSuccessResponse(echoString, "text/plain")
			conn.Write([]byte(response))
			continue	
		}

		// user-agent endpoint
		if strings.HasPrefix(target, "/user-agent") {
			userAgentString := headerMap["User-Agent"]
			response := buildSuccessResponse(userAgentString, "text/plain")
			conn.Write([]byte(response))
			continue	
		}

		// files endpoint
		if strings.HasPrefix(target, "/files/") {
			fileNameString := strings.TrimPrefix(target, "/files/")

			// POST method
			if method == "POST" {
				contentLength, err := strconv.Atoi(headerMap["Content-Length"])
				if err != nil {
					fmt.Println("error parsing content length!", err.Error())
					conn.Write([]byte("HTTP/1.1 500 Internal Error\r\n\r\n"))
					continue	
				}

				// populate body
				body := make([]byte, contentLength)
				_, err = io.ReadFull(reader, body)

				path := filepath.Join(*fileDirectory, fileNameString)
				err = os.WriteFile(path, body, 0644)
				if err != nil {
					fmt.Println("error writing file!", err.Error())
					conn.Write([]byte("HTTP/1.1 500 Internal Error\r\n\r\n"))
					continue
				}

				conn.Write([]byte("HTTP/1.1 201 Created\r\n\r\n"))
				continue
			}

			// de facto GET method
			path := filepath.Join(*fileDirectory, fileNameString)
			dat, err := os.ReadFile(path)
			if err != nil {
				fmt.Println("error reading file!", err.Error())
				conn.Write([]byte("HTTP/1.1 404 Not Found\r\n\r\n"))
				continue
			}
			body := string(dat)
			response := buildSuccessResponse(body, "application/octet-stream")
			conn.Write([]byte(response))
			continue
		}

		// Target check
		// Random path must return Not Found
		// Main path must return 200
		if target != "/" {
			conn.Write([]byte("HTTP/1.1 404 Not Found\r\n\r\n"))
		} else {
			conn.Write([]byte("HTTP/1.1 200 OK\r\n\r\n"))
		}	
	}
}

func main() {
	fmt.Println("Logs from your program will appear here!")

	fileDirectory = flag.String("directory", "", "directory to serve files from")
	flag.Parse()

	l, err := net.Listen("tcp", "0.0.0.0:4221")
	if err != nil {
		fmt.Println("Failed to bind to port 4221")
		os.Exit(1)
	}

	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			os.Exit(1)
		}

		go handleConnection(conn)
	}
}
