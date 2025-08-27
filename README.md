# Simple TCP Chat Application

## Overview
This is a simple TCP-based chat application written in Go. It consists of two programs: a client and a server, enabling basic text-based communication over a TCP connection. The server listens for incoming connections on port `8080`, and the client connects to the server to send and receive messages.

## Features
- **Client-Server Communication**: The client and server can send and receive messages in real-time.
- **Concurrent Message Handling**: Uses goroutines to handle sending and receiving messages concurrently.
- **Simple Interface**: Messages are sent and received via the terminal/console.
- **Graceful Connection Handling**: Connections are properly closed using `defer`.
- **Logging**: Uses `slog` for logging connection details and errors.

## Prerequisites
- **Go**: Ensure you have Go installed (version 1.16 or later recommended).
- **Network Access**: The server must be running on a machine accessible by the client (e.g., `localhost`).

## Installation
1. Clone or download the project to your local machine.
2. Ensure you have Go installed. You can verify this by running:
   ```bash
   go version
   ```
3. Place the `client.go` and `server.go` files in your project directory.

## Usage
### Running the Server
1. Navigate to the directory containing `server.go`.
2. Run the server:
   ```bash
   go run server.go
   ```
3. The server will start listening on `localhost:8080` and log a message to confirm.

### Running the Client
1. Open a new terminal window.
2. Navigate to the directory containing `client.go`.
3. Run the client:
   ```bash
   go run client.go
   ```
4. The client will connect to the server at `localhost:8080`.

### Sending Messages
- **Server**: Type a message in the server terminal and press Enter to send it to the client. Type `q` to quit the server.
- **Client**: Type a message in the client terminal and press Enter to send it to the server.
- Messages from the client are prefixed with `Client>` on the server, and messages from the server are prefixed with `SERVER:` on the client.

### Example
**Server Terminal**:
```bash
$ go run server.go
INFO Listening on :8080
Client> Hello from client!
Server> Hi client!
```

**Client Terminal**:
```bash
$ go run client.go
INFO address localhost:8080
SERVER: Hi client!
```

## Code Structure
- **client.go**: Contains the client-side logic for connecting to the server, sending messages from standard input, and receiving messages from the server.
- **server.go**: Contains the server-side logic for listening for connections, accepting a client, sending messages, and receiving messages from the client.

## Notes
- The server currently accepts only one client connection at a time.
- The application does not handle multiple clients concurrently.
- Error handling is basic; it logs errors and terminates the connection if an issue occurs.
- To stop the server, type `q` in the server terminal.

## Potential Improvements
- Add support for multiple clients using goroutines for each connection.
- Implement a more robust message protocol (e.g., JSON or custom delimiters).
- Add authentication or user identification for clients.
- Enhance error handling for network interruptions.

## License
This project is licensed under the MIT License.