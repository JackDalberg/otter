package otter

import (
	"context"
	"time"
)

type Server struct {
	document *Document
	clients  []Client

	pending []Operation
}

func NewServer(document *Document) *Server {
	return &Server{
		document: document,
	}
}

func (s *Server) Submit(ctx context.Context)
func (s *Server) Run(ctx context.Context, flushInterval time.Duration)
func (s *Server) Subscribe(client Client) <-chan []CommittedOperation
func (s *Server) Unsubscribe(client Client)
func (s *Server) processPending() ([]CommittedOperation, error)

func (s *Server) publish(ops []CommittedOperation) {
	toSend := make([]CommittedOperation, len(ops))
	for _, client := range s.clients {
		toSend = toSend[:0]
		for _, op := range ops {
			if client.ID() == op.ID {
				continue
			}
			toSend = append(toSend, op)
		}
		client.WriteJSON(Message[[]CommittedOperation]{
			Type: Message,
		})
	}
}
