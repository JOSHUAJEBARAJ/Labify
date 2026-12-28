package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/coder/websocket"
)

func main() {

	if len(os.Args) != 2 {
		log.Fatal("Usage: terminal-test <session-id>")
	}

	sessionID := os.Args[1]

	endpoint := "ws://localhost:8080/api/labs/" +
		sessionID + "/terminal"

	ctx, cancel := context.WithTimeout(
		context.Background(),
		45*time.Second,
	)
	defer cancel()

	conn, _, err := websocket.Dial(ctx, endpoint, nil)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.CloseNow()

	log.Println("WebSocket connected")

	commands := "pwd\rhostname\rprintf 'LABIFY_%s_OK\\n' TERMINAL\rexit\r"

	err = conn.Write(
		ctx,
		websocket.MessageBinary,
		[]byte(commands),
	)
	if err != nil {
		log.Fatal(err)
	}

	var output strings.Builder

	for {
		_, data, err := conn.Read(ctx)
		if err != nil {
			log.Fatal(err)
		}

		fmt.Print(string(data))
		output.Write(data)

		if strings.Contains(output.String(), "LABIFY_TERMINAL_OK") {
			log.Println("Terminal test passed")
			return
		}
	}
}
