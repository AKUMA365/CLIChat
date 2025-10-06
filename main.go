package main

import (
	"fmt"
	_ "fmt"
	"net"
)

var clients []net.Conn

func main() {
	InitDB()
	lp, _ := net.Listen("tcp", ":8080")
	if lp == nil {
		fmt.Println("Error listening:", lp)
	}
	defer lp.Close()
	fmt.Println("The server is running on port 8080")

	for {
		conn, _ := lp.Accept()
		clients = append(clients, conn)

		go handleConnection(conn)
	}
}
