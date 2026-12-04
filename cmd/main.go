package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"otter/broker"
	"otter/document"
	"otter/operation"

	"github.com/gorilla/websocket"
)

func main() {
	code := run(os.Stdin, os.Stdout, os.Stderr, os.Args)
	if code != 0 {
		os.Exit(code)
	}
}

const usageText = `usage: otter start

`

func run(stdin io.Reader, stdout, stderr io.Writer, args []string) (code int) {
	// Make flag set and parse options here. Maybe even decouple into sub cmds.
	if len(args) < 2 {
		fmt.Fprint(stderr, usageText)
		return 64
	}
	switch args[1] {
	case "start":
		return startCmd(stdout, stderr)
	case "help", "-h", "--help":
		fmt.Fprint(stderr, usageText)
		return 0
	}
	fmt.Fprint(stderr, usageText)
	return 64
}

var globalBroker *broker.Broker
var globalManager *document.Manager

func startCmd(stdout, stderr io.Writer) (code int) {
	address := "localhost:8090"
	fmt.Fprintf(stdout, "otter starting up at %s\n", address)

	globalBroker = broker.New()
	globalManager = document.NewManager([]rune("Document from cmd/main.go"), *globalBroker)

	mux := http.DefaultServeMux
	mux.HandleFunc("/{roomId}/ws", upgradeHandler)
	mux.Handle("/", http.FileServer(http.Dir("./js")))
	http.ListenAndServe(address, mux)

	return 0
}

var upgrader = &websocket.Upgrader{
	ReadBufferSize:  4 * 1024,
	WriteBufferSize: 4 * 1024,
}

type message struct {
	Type broker.MessageType `json:"type"`
	Body json.RawMessage    `json:"body"`
}

func upgradeHandler(w http.ResponseWriter, r *http.Request) {

	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}

	// Reads and dispatches client messages
	msgCount := 1
	client := &broker.WebsocketClient{Conn: ws}
	globalBroker.AddClient(client)
	for {
		log.Printf("Message %d:\n", msgCount)
		var msg message
		err := ws.ReadJSON(&msg)
		if err != nil {
			log.Println(err)
			return
		}
		log.Printf("Main: %+v\n", msg)

		switch msg.Type {
		case broker.Transforms:
			var req = struct {
				Transform operation.Transform `json:"transform"`
			}{}
			json.Unmarshal(msg.Body, &req)
			globalBroker.TransformIn <- broker.TransformsRequest{
				Sender:    client,
				Transform: req.Transform,
			}

		case broker.Subscribe:
			globalBroker.SubscribeIn <- broker.SubscribeRequest{
				Sender: client,
			}

		case "unsubscribe":

		}
		msgCount++
	}
}
