💬 Go TCP Chat — client-server chat with authentication, registration and database
🇬🇧 Description

This is a simple client-server chat written in Go, using the standard net library and GORM for working with a SQLite database.

Users can:

Register with a unique username and password

Log in to their account

(optionally) chat with others after login

⚙️ Technologies

Go (Golang)

GORM — ORM for database operations

SQLite — lightweight built-in database

net — Go standard library for TCP networking

🧑‍💻 Usage

When you start the client, you’ll see:
👋 Hello! Enter 1 to log in, 2 to register:

Type 1 to log in or 2 to register.

Registration creates a new record in chat.db.

Login checks credentials in the SQLite database.

📁 Project structure
go-chat/
│
├── server/
│   └── main.go        # Server-side code
│
├── client/
│   └── main.go        # Client-side code
│
├── chat.db            # SQLite database (auto-created)
│
└── README.md
