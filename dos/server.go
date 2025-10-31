package main

import (
	"fmt"
	"net"
	"net/rpc"
	"sync"
)

// ChatServer holds chat messages and a mutex to protect shared data
type ChatServer struct {
	messages []string
	mu       sync.Mutex
}

// MessageArgs is what the client sends (includes name + text)
type MessageArgs struct {
	Name string
	Text string
}

// HistoryReply is what the server sends back (chat history)
type HistoryReply struct {
	Messages []string
}

// SendMessage adds a new message to the chat history
func (c *ChatServer) SendMessage(args *MessageArgs, reply *string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	message := fmt.Sprintf("%s: %s", args.Name, args.Text)
	c.messages = append(c.messages, message)
	*reply = "Message received"
	return nil
}

// GetHistory returns the entire chat history
func (c *ChatServer) GetHistory(_ *struct{}, reply *HistoryReply) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Return a copy of the message list
	reply.Messages = append([]string{}, c.messages...)
	return nil
}

func main() {
	server := new(ChatServer)
	err := rpc.Register(server)
	if err != nil {
		fmt.Println("Error registering server:", err)
		return
	}

	listener, err := net.Listen("tcp", ":1234")
	if err != nil {
		fmt.Println("Error starting server:", err)
		return
	}
	defer listener.Close()

	fmt.Println("Chat server is running on port 1234...")

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Connection error:", err)
			continue
		}
		go rpc.ServeConn(conn)
	}
}
