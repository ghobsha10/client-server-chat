package main

import (
	"bufio"
	"fmt"
	"log"
	"net/rpc"
	"os"
	"strings"
)

// Same structs must exist here too
type MessageArgs struct {
	Name string
	Text string
}

type HistoryReply struct {
	Messages []string
}

func main() {
	client, err := rpc.Dial("tcp", "localhost:1234")
	if err != nil {
		log.Fatal("Connection error:", err)
	}
	defer client.Close()

	fmt.Println("Connected to chat server.")
	
	// Request name from user
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter your name: ")
	nameInput, _ := reader.ReadString('\n')
	name := strings.TrimSpace(nameInput)
	if name == "" {
		name = "messi"
	}
	
	fmt.Printf("Welcome, %s!\n", name)
	fmt.Println("Type your message and press Enter. Type 'exit' to quit.\n")

	for {
		fmt.Print("You: ")
		text, _ := reader.ReadString('\n')
		text = strings.TrimSpace(text)

		if text == "exit" {
			fmt.Println("Goodbye!")
			break
		}

		var reply string
		err = client.Call("ChatServer.SendMessage", &MessageArgs{Name: name, Text: text}, &reply)
		if err != nil {
			log.Println("Error sending message:", err)
			continue
		}

		var history HistoryReply
		err = client.Call("ChatServer.GetHistory", new(struct{}), &history)
		if err != nil {
			log.Println("Error getting history:", err)
			continue
		}

		fmt.Println("\n--- Chat History ---")
		for _, msg := range history.Messages {
			fmt.Println(msg)
		}
		fmt.Println("--------------------")
	}
}
