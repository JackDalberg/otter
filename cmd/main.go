package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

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

func startCmd(stdout, stderr io.Writer) (code int) {
	fmt.Fprint(stdout, "otter starting up... but not really yet\n")

	mux := http.DefaultServeMux
	mux.HandleFunc("/{roomId}/ws", upgradeHandler)
	mux.Handle("/", http.FileServer(http.Dir("./client")))
	http.ListenAndServe("localhost:8090", mux)

	return 0
}

var upgrader = &websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

func upgradeHandler(w http.ResponseWriter, r *http.Request) {

	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}

	for {
		type req struct {
			Type string          `json:"type"`
			Body json.RawMessage `json:"body"`
		}
		msgType, msg, err := ws.ReadMessage()
		if err != nil {
			log.Println(err)
			return
		}

		log.Println(string(msg))

		err = ws.WriteMessage(msgType, msg)
		if err != nil {
			log.Println(err)
			return
		}
	}
}
