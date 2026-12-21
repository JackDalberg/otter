package main

import (
	"context"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/JackDalberg/otter"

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
	server := otter.NewServer(ctx)

	jsFS, err := fs.Sub(otter.WebFS, "js")
	if err != nil {
		panic(err)
	}
	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(jsFS)))
	mux.HandleFunc("GET /rooms/{roomName}", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, jsFS, "room.html")
	})
	mux.HandleFunc("GET /ws/{roomName}", server.HandleRoomSub)
	mux.HandleFunc("GET /auth", server.HandleAuth)

	// Authed routes for making rooms.
	mux.HandleFunc("POST /rooms", server.RequireHost(server.HandleCreateRoom))
	mux.HandleFunc("/{$}", server.RequireHost(func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, jsFS, "index.html")
	}))

	addr := localIP() + ":8090"
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}

	host, port, _ := net.SplitHostPort(ln.Addr().String())
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "localhost"
	}
	log.Printf("Host UI: http://%s/auth?token=%s", net.JoinHostPort(host, port), server.AuthToken)

	httpServer := http.Server{Handler: mux}
	go httpServer.Serve(ln)

	<-ctx.Done()
	httpServer.Shutdown(context.Background())
}

func localIP() string {
	conn, err := net.Dial("udp", "1.1.1.1:80")
	if err != nil {
		return ""
	}
	defer conn.Close()
	return conn.LocalAddr().(*net.UDPAddr).IP.String()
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
