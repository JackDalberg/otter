package otter

import (
	"context"
	"encoding/base64"
	"math/rand"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

type Server struct {
	ctx       context.Context
	AuthToken string
	// mu owns all fields under it
	mu         sync.Mutex
	prng       rand.Rand
	rooms      map[string]*Room
	passwords  map[string]string
	wsHandlers map[string]*WSHandler
}

func NewServer(ctx context.Context) *Server {
	s := &Server{
		ctx:        ctx,
		prng:       *rand.New(rand.NewSource(time.Now().Unix())),
		rooms:      make(map[string]*Room),
		passwords:  make(map[string]string),
		wsHandlers: make(map[string]*WSHandler),
	}
	s.AuthToken = s.randStr()
	return s
}

func (s *Server) HandleRoomSub(w http.ResponseWriter, r *http.Request) {
	roomName := r.PathValue("roomName")
	s.mu.Lock()
	if _, ok := s.rooms[roomName]; !ok {
		s.mu.Unlock()
		return
	}

	password := r.URL.Query().Get("password")
	if s.passwords[roomName] != password {
		s.mu.Unlock()
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	wsh := s.wsHandlers[roomName]
	s.mu.Unlock()

	wsh.ServeWS(w, r)
}

func (s *Server) HandleCreateRoom(w http.ResponseWriter, r *http.Request) {
	name := r.FormValue("name")

	if name == "" || strings.Contains(name, "/") {
		http.Error(w, "invalid room name", http.StatusBadRequest)
		return
	}

	s.mu.Lock()
	_, ok := s.rooms[name]
	if ok {
		s.mu.Unlock()
		http.Error(w, "room already created", http.StatusConflict)
		return
	}

	password := s.randStr()
	s.newRoom(name, password, nil)
	s.mu.Unlock()

	target := "/rooms/" + url.PathEscape(name)
	q := url.Values{}
	q.Set("password", password)
	target += "?" + q.Encode()

	http.Redirect(w, r, target, http.StatusSeeOther)
}

func (s *Server) HandleAuth(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	if token != s.AuthToken {
		time.Sleep(15 * time.Second)
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "auth-token",
		Value:    s.AuthToken,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) RequireHost(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.isHost(r) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		next(w, r)
	}
}

func (s *Server) newRoom(name, password string, doc *Document) {
	if doc == nil {
		doc = NewDocument([]rune(""))
	}
	r := NewRoom(doc)
	s.rooms[name] = r
	s.passwords[name] = password
	s.wsHandlers[name] = NewWSHandler(r)
	go r.Run(s.ctx)
}

func (s *Server) isHost(r *http.Request) bool {
	c, err := r.Cookie("auth-token")
	if err != nil {
		return false
	}
	if c.Value == s.AuthToken {
		return true
	}
	time.Sleep(15 * time.Second)
	return false
}

func (s *Server) randStr() string {
	token := [32]byte{}
	n, err := s.prng.Read(token[:])
	if err != nil {
		panic(err)
	}
	if n != 32 {
		panic("error reading 32 random bytes")
	}
	return base64.RawURLEncoding.EncodeToString(token[:])
}
