package main

import (
	// "bufio"
	// "context"
	"fmt"
	// "net/url"
	// "os"
	// "strings"
	"linetty/internal/TUI"
	// "github.com/coder/websocket"
)


func main() {
	if err := tui.Run(); err != nil {
		fmt.Println("Error:", err)
	}
}
// const serverURL = "wss://linetty-edge.sovernlab.workers.dev"

// func recieveMsgs(conn *websocket.Conn, ctx context.Context, disconnected chan<- error) {
// 	for {
// 		_, message, err := conn.Read(ctx)
// 		if err != nil {
// 			if ctx.Err() == nil {
// 				disconnected <- err
// 			}

// 			return
// 		}

// 		fmt.Printf("\n%s\n> ", string(message))
// 	}
// }

// func connectToRoom(ctx context.Context, username string, room string) (*websocket.Conn, error) {
// 	endpoint := strings.TrimRight(serverURL, "/") + "/room/" + url.PathEscape(room) + "?username=" + url.QueryEscape(username)

// 	conn, _, err := websocket.Dial(ctx, endpoint, nil)
// 	if err != nil {
// 		return nil, err
// 	}

// 	return conn, nil

// }

// func main() {
// 	reader := bufio.NewReader(os.Stdin)
// 	ctx, cancel := context.WithCancel(context.Background())

// 	fmt.Println("Welcome to Linetty!")

// 	fmt.Print("Enter your username: ")
// 	username, err := reader.ReadString('\n')
// 	if err != nil {
// 		fmt.Println("Could not read username:", err)
// 		return
// 	}

// 	username = strings.TrimSpace(username)

// 	fmt.Print("Enter room name: ")
// 	room, err := reader.ReadString('\n')
// 	if err != nil {
// 		fmt.Println("Could not read room:", err)
// 		return
// 	}

// 	room = strings.TrimSpace(room)

// 	if room == "" {
// 		room = "general"
// 	}

// 	conn, err := connectToRoom(ctx, username, room)
// 	if err != nil {
// 		fmt.Println("Connection failed:", err)

// 		return
// 	}
// 	defer cancel()

// 	defer conn.Close(
// 		websocket.StatusNormalClosure,
// 		"Leaving Linetty",
// 	)

// 	fmt.Println("Connected to Linetty!")
// 	fmt.Println("Room:", room)
// 	fmt.Println("Type /quit to exit.")
// 	fmt.Println("--------------------------------")

// 	disconnected := make(chan error, 1)
// 	go recieveMsgs(conn, ctx, disconnected)

// 	// sending messages
// 	for {
// 		select {
// 		case err := <-disconnected:
// 			fmt.Println("\nConnection lost: ", err)
// 			return
// 		default:
// 		}
// 		fmt.Print("> ")

// 		message, err := reader.ReadString('\n')
// 		if err != nil {
// 			fmt.Println("Input error:", err)
// 			return
// 		}

// 		message = strings.TrimSpace(message)

// 		if message == "" {
// 			continue
// 		}

// 		if message == "/quit" {
// 			fmt.Println("Leaving Linetty...")
// 			return
// 		}

// 		if strings.HasPrefix(message, "/join ") {
// 			newRoom := strings.TrimSpace(strings.TrimPrefix(message, "/join "))

// 			if newRoom == "" {
// 				fmt.Println("Usage: /join <room>")
// 				return
// 			}

// 			newConn, err := connectToRoom(ctx, username, newRoom)
// 			if err != nil {
// 				fmt.Println("Could not join room: ", err)
// 				continue
// 			}
// 			cancel()
// 			conn.Close(websocket.StatusNormalClosure, "Switching rooms...")
// 			ctx, cancel = context.WithCancel(context.Background())
// 			conn = newConn
// 			room = newRoom
// 			disconnected := make(chan error, 1)
// 			go recieveMsgs(conn, ctx, disconnected)

// 			fmt.Println("Joined room: ", room)
// 			continue
// 		}

// 		err = conn.Write(
// 			ctx,
// 			websocket.MessageText,
// 			[]byte(message),
// 		)

// 		if err != nil {
// 			fmt.Println("Send error:", err)
// 			return
// 		}
// 	}
// }
