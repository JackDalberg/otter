package otter

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

type ClientID uint64

type WSHandler struct {
	room     *Room
	upgrader websocket.Upgrader
}

func NewWSHandler(room *Room) *WSHandler {
	return &WSHandler{
		room: room,
	}
}

func (ws *WSHandler) ServeWS(w http.ResponseWriter, r *http.Request) {
	conn, err := ws.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Print(err)
		return
	}
	defer conn.Close()

	sub, err := ws.room.Subscribe(r.Context())
	if err != nil {
		log.Print(err)
		conn.WriteJSON(Message[ErrorPayload]{Type: MessageError, Body: ErrorPayload{Message: err.Error()}})
		return
	}
	defer ws.room.Unsubscribe(context.Background(), sub.ClientID)

	err = conn.WriteJSON(Message[SnapshotPayload]{
		Type: MessageSnapshot,
		Body: SnapshotPayload{
			ClientID: sub.ClientID,
			Content:  string(sub.Content),
			Version:  sub.Version,
		},
	})
	if err != nil {
		log.Print(err)
		return
	}

	connCtx, cancel := context.WithCancel(r.Context())
	defer cancel()

	context.AfterFunc(connCtx, func() { _ = conn.Close() })

	outCh := make(chan any, 64)
	var wg sync.WaitGroup
	wg.Go(func() { ws.writeLoop(connCtx, conn, sub.Ops, outCh, cancel) })

	ws.readLoop(connCtx, conn, sub.ClientID, outCh)
	cancel()
	wg.Wait()
}

func (ws *WSHandler) writeLoop(ctx context.Context, conn *websocket.Conn, ops <-chan CommittedOperation, outCh chan any, cancel context.CancelFunc) {
	defer cancel()
	for {
		select {
		case <-ctx.Done():
			return
		case msg := <-outCh:
			err := conn.WriteJSON(msg)
			if err != nil {
				return
			}
		case op, ok := <-ops:
			if !ok {
				return
			}
			err := conn.WriteJSON(Message[CommittedOperation]{Type: MessageOperation, Body: op})
			if err != nil {
				return
			}
		}
	}
}

func (ws *WSHandler) readLoop(ctx context.Context, conn *websocket.Conn, id ClientID, outCh chan any) {
	for {
		incoming := IncomingMessage{}
		err := conn.ReadJSON(&incoming)
		if err != nil {
			return
		}
		switch incoming.Type {
		case MessageOperation:
			op := Operation{}
			err := json.Unmarshal(incoming.Body, &op)
			if err != nil {
				msg := Message[ErrorPayload]{Type: MessageError, Body: ErrorPayload{Message: err.Error()}}
				if !sendOut(ctx, outCh, msg) {
					return
				}
				continue
			}
			op.ID = id
			committed, err := ws.room.Submit(ctx, op)
			if err != nil {
				msg := Message[ErrorPayload]{Type: MessageError, Body: ErrorPayload{Message: err.Error()}}
				if !sendOut(ctx, outCh, msg) {
					return
				}
				continue
			}
			msg := Message[CommittedOperation]{Type: MessageAck, Body: committed}
			if !sendOut(ctx, outCh, msg) {
				return
			}
		default:
			msg := Message[ErrorPayload]{Type: MessageError, Body: ErrorPayload{Message: "unknown message type"}}
			if !sendOut(ctx, outCh, msg) {
				return
			}
		}
	}
}

func sendOut(ctx context.Context, outCh chan any, msg any) bool {
	select {
	case outCh <- msg:
		return true
	case <-ctx.Done():
		return false
	}
}
