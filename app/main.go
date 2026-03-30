package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"maps"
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

func buildResponse(statusLine string, responseHeaders map[string]string, body string) string {

	headers := make(map[string]string)
	maps.Copy(headers, responseHeaders)

	headers["Content-Length"] = strconv.Itoa(len(body))

	headerLines := []string{statusLine}
	for key, value := range headers {
		headerLines = append(headerLines, fmt.Sprintf("%s: %s", key, value))
	}
	headerLines = append(headerLines, "", body)

	return strings.Join(headerLines, "\r\n")
}

func acceptsEncoding(header string, target string) bool {
	for _, part := range strings.Split(header, ",") {
		if strings.TrimSpace(part) == target {
			return true
		}
	}
	return false
}

func handleConnection(conn net.Conn) {
	// deferring will run this whenever the function finishes
	defer conn.Close()

	reader := bufio.NewReader(conn)

	for {

		requestLine, err := parseLine(reader)
		if err != nil {
			fmt.Println("Error parsing request line: ", err.Error())
			return
		}

		split := strings.SplitN(requestLine, " ", 3)
		method, target, _ := split[0], split[1], split[2]

		requestHeaders := make(map[string]string)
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
			requestHeaders[split[0]] = strings.TrimSpace(split[1])
		}

		responseHeaders := map[string]string{"Content-Type": "text/plain"}

		if requestHeaders["Connection"] == "close" {
			responseHeaders["Connection"] = "close"
		}

		if acceptsEncoding(requestHeaders["Accept-Encoding"], "gzip") {
			responseHeaders["Content-Encoding"] = "gzip"
		}

		var response string
		switch {

		// echo endpoint
		case strings.HasPrefix(target, "/echo/"):
			echoString := strings.TrimPrefix(target, "/echo/")
			response = buildResponse("HTTP/1.1 200 OK", responseHeaders, echoString)

		// user-agent endpoint
		case strings.HasPrefix(target, "/user-agent"):
			userAgentString := requestHeaders["User-Agent"]
			response = buildResponse("HTTP/1.1 200 OK", responseHeaders, userAgentString)

		// files endpoint
		case strings.HasPrefix(target, "/files/"):
			fileNameString := strings.TrimPrefix(target, "/files/")

			// POST method
			if method == "POST" {
				contentLength, err := strconv.Atoi(requestHeaders["Content-Length"])
				if err != nil {
					fmt.Println("error parsing content length!", err.Error())
					response = buildResponse("HTTP/1.1 500 Internal Server Error", responseHeaders, "")
					break
				}

				// populate body
				body := make([]byte, contentLength)
				_, err = io.ReadFull(reader, body)
				if err != nil {
					fmt.Println("error reading request body!", err.Error())
					response = buildResponse("HTTP/1.1 500 Internal Server Error", responseHeaders, "")
					break
				}

				path := filepath.Join(*fileDirectory, fileNameString)
				err = os.WriteFile(path, body, 0644)
				if err != nil {
					fmt.Println("error writing file!", err.Error())
					response = buildResponse("HTTP/1.1 500 Internal Server Error", responseHeaders, "")
					break
				}

				response = buildResponse("HTTP/1.1 201 Created", responseHeaders, "")
				break
			}

			// de facto GET method
			path := filepath.Join(*fileDirectory, fileNameString)
			dat, err := os.ReadFile(path)
			if err != nil {
				fmt.Println("error reading file!", err.Error())
				response = buildResponse("HTTP/1.1 404 Not Found", responseHeaders, "")
				break
			}
			body := string(dat)
			responseHeaders["Content-Type"] = "application/octet-stream"
			response = buildResponse("HTTP/1.1 200 OK", responseHeaders, body)

		// Target check
		// Random path must return Not Found
		// Main path must return 200
		case target != "/":
			response = buildResponse("HTTP/1.1 404 Not Found", responseHeaders, "")

		case target == "/":
			response = buildResponse("HTTP/1.1 200 OK", responseHeaders, "")
		}
		conn.Write([]byte(response))
		if requestHeaders["Connection"] == "close" {
			return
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
