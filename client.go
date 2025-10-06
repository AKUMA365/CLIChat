package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func main() {
	conn, err := net.Dial("tcp", "localhost:8080")
	if err != nil {
		fmt.Println("Error conected:", err)
		return
	}
	defer conn.Close()
	fmt.Println("Connected to the server")

	go func() {
		reader := bufio.NewReader(conn)
		for {
			message, _ := reader.ReadString('\n')
			fmt.Print("→ " + message)
		}
	}()

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		text := scanner.Text() + "\n"
		conn.Write([]byte(text))
	}
}
