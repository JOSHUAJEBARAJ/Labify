package main

import (
	"context"
	"log"
	"net/http/httptest"
	"strings"
	"time"

	"github.com/JOSHUAJEBARAJ/Labify/internal/api"
	"github.com/coder/websocket"
)

func main() {

	server := api.NewServer(nil, nil, nil, nil, nil, nil)

	testServer := httptest.NewServer(server.Handler())
	defer testServer.Close()

	endpoint := "ws" +
		strings.TrimPrefix(testServer.URL, "http") +
		"/ws/echo"

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	conn, _, err := websocket.Dial(ctx, endpoint, nil)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.CloseNow()

	message := "Hello from Labify"

	err = conn.Write(
		ctx,
		websocket.MessageText,
		[]byte(message),
	)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("Sent: %s", message)

	_, response, err := conn.Read(ctx)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("Received: %s", response)

	if string(response) != message {
		log.Fatal("Echo response does not match")
	}

	log.Println("WebSocket test passed")
}
