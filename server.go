package otter

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"sync"
)

type Server struct {
	ctx        context.Context
	roomsMu    sync.Mutex
	rooms      map[string]*Room
	passwords  map[string]string
	wsHandlers map[string]*WSHandler
}

func NewServer(ctx context.Context) *Server {
	s := &Server{
		ctx:        ctx,
		rooms:      make(map[string]*Room),
		passwords:  make(map[string]string),
		wsHandlers: make(map[string]*WSHandler),
	}
	return s
}

func (s *Server) HandleRoomSub(w http.ResponseWriter, r *http.Request) {
	roomName := r.PathValue("roomName")
	if _, ok := s.rooms[roomName]; !ok {
		return
	}
	password := r.URL.Query().Get("password")
	if s.passwords[roomName] != password {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	s.wsHandlers[roomName].ServeWS(w, r)
}

func (s *Server) HandleCreateRoom(w http.ResponseWriter, r *http.Request) {
	name := r.FormValue("name")
	password := r.FormValue("password")

	if name == "" || strings.Contains(name, "/") {
		http.Error(w, "invalid room name", http.StatusBadRequest)
		return
	}

	if _, ok := s.rooms[name]; ok {
		http.Error(w, "room already created", http.StatusConflict)
		return
	}

	s.NewRoom(name, password, nil)

	target := "/rooms/" + url.PathEscape(name)
	q := url.Values{}
	q.Set("password", password)
	target += "?" + q.Encode()

	http.Redirect(w, r, target, http.StatusSeeOther)
}

func (s *Server) NewRoom(name, password string, doc *Document) {
	if doc == nil {
		doc = NewDocument([]rune(""))
	}
	r := NewRoom(doc)
	s.roomsMu.Lock()
	s.rooms[name] = r
	s.passwords[name] = password
	s.wsHandlers[name] = NewWSHandler(r)
	s.roomsMu.Unlock()
	go r.Run(s.ctx)
}
