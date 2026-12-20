package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
)

// Ensures gofmt doesn't remove the "net" and "os" imports in stage 1 (feel free to remove this!)
var _ = net.Listen
var _ = os.Exit

func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Println("Logs from your program will appear here!")

	// Uncomment the code below to pass the first stage
	//
	l, err := net.Listen("tcp", "0.0.0.0:6379")
	if err != nil {
		fmt.Println("Failed to bind to port 6379")
		os.Exit(1)
	}

	for {
		conn, err := l.Accept()

		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			os.Exit(1)
		}

		go HandleConnection(conn)

	}

}

func HandleConnection(conn net.Conn) {
	defer conn.Close()

	// io.Copy(os.Stdout, conn)

	scanner := bufio.NewScanner(conn)

	for scanner.Scan() {
		text := scanner.Text()
		fmt.Println(text)

		if strings.ToLower(text) == "ping" {
			HandlePing(conn)
		}
	}
}

func HandlePing(conn net.Conn) {

	response := "+PONG\r\n"

	_, err := conn.Write([]byte(response))
	if err != nil {
		fmt.Println("fuck, can't write")
		os.Exit(1)
	}

}
