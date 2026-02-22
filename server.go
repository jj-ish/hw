package main

import (
	"fmt"
	"net"
	"os"
)

func main() {
	PORT := ":8080"
	listener, err := net.Listen("tcp", PORT)
	if err != nil {
		fmt.Println("Error:", err.Error())
		os.Exit(1)
	}

	defer listener.Close()

	for {
		connection, err := listener.Accept()
		if err != nil {
			fmt.Println("Error:", err.Error())
			continue
		}
		go handle(connection)
	}
}

func handle(connection net.Conn) {
	defer connection.Close()
	connection.Write([]byte("OK\n"))
}