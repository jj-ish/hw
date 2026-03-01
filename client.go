package main

import (
	"fmt"
	"os"
	"net"
	"bufio"
)

func main() {
	connection, err := net.Dial("tcp", "localhost:8080")
	if err != nil {
		fmt.Println("Error:", err.Error())
		os.Exit(1)
	}
	defer connection.Close()

	response, err := bufio.NewReader(connection).ReadString('\n')
	if err != nil {
		fmt.Println("Error:", err.Error())
		os.Exit(1)
	}
	if response != "OK\n" {
		fmt.Println("Wrong response:", response)
	} else {
		fmt.Println("Success")
	}

}