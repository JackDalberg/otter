package otter

import "github.com/gorilla/websocket"

type ClientID uint64

type Client interface {
	WriteJSON(data any) error
	ID() ClientID
	SetID(id ClientID)
}

type WebsocketClient struct {
	conn *websocket.Conn
	id   ClientID
}

func NewWebsocketClient(conn *websocket.Conn) *WebsocketClient {
	return &WebsocketClient{conn: conn}
}

func (w *WebsocketClient) WriteJSON(data any) error {
	return w.conn.WriteJSON(data)
}

func (w *WebsocketClient) ID() ClientID {
	return w.id
}

func (w *WebsocketClient) SetID(id ClientID) {
	w.id = id
}
