package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
)

func handleConnection(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)

	conn.Write([]byte("👋 Hi! Enter 1 to log in, 2 to register:\n"))
	option, _ := reader.ReadString('\n')
	option = strings.TrimSpace(option)

	switch option {
	case "1":
		login(conn, reader)
	case "2":
		register(conn, reader)
	default:
		conn.Write([]byte("❌ Incorrect selection. Please try again.\n"))
	}
}

func broadcast(message string, sender net.Conn) {
	for _, client := range clients {
		if client != sender {
			client.Write([]byte(message))
		}
	}
}

func removeClient(conn net.Conn) {
	for i, c := range clients {
		if c == conn {
			clients = append(clients[:i], clients[i+1:]...)
			break
		}
	}
}

func register(conn net.Conn, reader *bufio.Reader) {
	conn.Write([]byte("Enter your name: "))
	username, _ := reader.ReadString('\n')
	username = strings.TrimSpace(username)

	conn.Write([]byte("Enter your password: "))
	password, _ := reader.ReadString('\n')
	password = strings.TrimSpace(password)

	var existing User
	result := DB.Where("username = ?", username).First(&existing)
	if result.Error == nil {
		conn.Write([]byte("A user with this name already exists.\n"))
		return
	}

	user := User{Username: username, Password: password}
	DB.Create(&user)

	conn.Write([]byte("✅ Registration successful!\n"))
}

func login(conn net.Conn, reader *bufio.Reader) {
	conn.Write([]byte("Enter your name: "))
	username, _ := reader.ReadString('\n')
	username = strings.TrimSpace(username)

	conn.Write([]byte("Введите пароль: "))
	password, _ := reader.ReadString('\n')
	password = strings.TrimSpace(password)

	var user User
	result := DB.Where("username = ? AND password = ?", username, password).First(&user)
	if result.Error != nil {
		conn.Write([]byte("❌ Incorrect username or password\n"))
		return
	}

	conn.Write([]byte(fmt.Sprintf("Welcome, %s!\n", user.Username)))
}
