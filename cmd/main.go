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
	fmt.Fprint(stdout, "otter starting up... but not really yet\n")

	globalBroker = broker.New()
	go globalBroker.Run()
	globalManager = document.NewManager([]rune(""), *globalBroker)
	go globalManager.Run()

	mux := http.DefaultServeMux
	mux.HandleFunc("/{roomId}/ws", upgradeHandler)
	mux.Handle("/", http.FileServer(http.Dir("./js")))
	http.ListenAndServe("localhost:8090", mux)

	return 0
}

var upgrader = &websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

type message struct {
	Type string          `json:"type"`
	Body json.RawMessage `json:"body"`
}

func upgradeHandler(w http.ResponseWriter, r *http.Request) {

	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}

	globalBroker.AddClient(ws)
	// go func() {
	// 	time.Sleep(2 * time.Second)
	// 	ws.WriteJSON(struct {
	// 		Type string `json:"type"`
	// 		Body any    `json:"body"`
	// 	}{
	// 		Type: "transforms",
	// 		Body: struct {
	// 			Transforms []operation.Transform `json:"transforms"`
	// 		}{
	// 			Transforms: []operation.Transform{
	// 				{Insert: "from server ", Version: 2},
	// 			},
	// 		},
	// 	})
	// }()
	for {
		var msg message
		err := ws.ReadJSON(&msg)
		if err != nil {
			log.Println(err)
			return
		}
		log.Printf("%#v\n", msg)

		switch msg.Type {
		case "transform":
			globalBroker.TransformIn <- broker.TransformsRequest{
				Sender: &broker.WebsocketClient{Conn: ws},
				Transform: operation.Transform{
					Position: 0,
					Delete:   0,
					Insert:   "From broker ",
					Version:  2,
				},
			}

		case "subscribe":
			globalBroker.SubscribeIn <- broker.SubscribeRequest{
				Sender: &broker.WebsocketClient{Conn: ws},
			}

		case "unsubscribe":

		}
	}
}
