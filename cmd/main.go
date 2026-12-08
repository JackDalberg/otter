package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"otter"

	"github.com/gorilla/websocket"
)

var upgrader = &websocket.Upgrader{
	ReadBufferSize:  4 * 1024,
	WriteBufferSize: 4 * 1024,
}

func main() {
	// code := run(os.Stdin, os.Stdout, os.Stderr, os.Args)
	//
	//	if code != 0 {
	//		os.Exit(code)
	//	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	doc := otter.NewDocument([]rune("Hello from otter!"))
	server := otter.NewServer(doc)
	go server.Run(ctx)

	wsh := otter.NewWSHandler(server)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ws", wsh.ServeWS)
	mux.Handle("/", http.FileServer(http.Dir("./js")))

	httpServer := http.Server{Addr: ":8090", Handler: mux}
	log.Printf("Starting document server on localhost:8090")
	go httpServer.ListenAndServe()

	<-ctx.Done()
	httpServer.Shutdown(context.Background())
}

//const usageText = `usage: otter start
//
//`

//func run(stdin io.Reader, stdout, stderr io.Writer, args []string) (code int) {
//	// Make flag set and parse options here. Maybe even decouple into sub cmds.
//	if len(args) < 2 {
//		fmt.Fprint(stderr, usageText)
//		return 64
//	}
//	switch args[1] {
//	case "start":
//		return startCmd(stdout, stderr)
//	case "help", "-h", "--help":
//		fmt.Fprint(stderr, usageText)
//		return 0
//	}
//	fmt.Fprint(stderr, usageText)
//	return 64
//}
