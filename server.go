package otter

import (
	"context"
	"errors"
	"log"
)

var ErrServerClosed = errors.New("server closed")

type Subscription struct {
	ClientID ClientID
	Content  []rune
	Version  uint64
	Ops      <-chan CommittedOperation
}

type submitReq struct {
	op    Operation
	reply chan submitResp
}

type submitResp struct {
	committed CommittedOperation
	err       error
}

type subscribeReq struct {
	reply chan subscribeResp
}

type subscribeResp struct {
	sub Subscription
}

type unsubscribeReq struct {
	id    ClientID
	reply chan struct{}
}

type snapshotReq struct {
	reply chan snapshotResp
}

type snapshotResp struct {
	content []rune
	version uint64
}

const defaultSubscriberBufSize = 64

type Server struct {
	document    *Document
	subscribers map[ClientID]chan CommittedOperation
	nextID      ClientID

	submitCh      chan submitReq
	subscribeCh   chan subscribeReq
	unsubscribeCh chan unsubscribeReq
	snapshotCh    chan snapshotReq

	done              chan struct{}
	subscriberBufSize int
}

func NewServer(document *Document) *Server {
	s := &Server{
		document:    document,
		subscribers: make(map[ClientID]chan CommittedOperation),

		submitCh:      make(chan submitReq),
		subscribeCh:   make(chan subscribeReq),
		unsubscribeCh: make(chan unsubscribeReq),
		snapshotCh:    make(chan snapshotReq),

		done:              make(chan struct{}),
		subscriberBufSize: defaultSubscriberBufSize,
	}
	return s
}

func (s *Server) Run(ctx context.Context) {
	defer s.shutdown()
	for {
		select {
		case <-ctx.Done():
			return
		case req := <-s.submitCh:
			s.handleSubmit(req)
		case req := <-s.subscribeCh:
			s.handleSubscribe(req)
		case req := <-s.unsubscribeCh:
			s.handleUnsubscribe(req)
		case req := <-s.snapshotCh:
			s.handleSnapshot(req)
		}
	}
}

func (s *Server) Subscribe(ctx context.Context) (Subscription, error) {
	req := subscribeReq{reply: make(chan subscribeResp, 1)}
	select {
	case s.subscribeCh <- req:
	case <-ctx.Done():
		return Subscription{}, ctx.Err()
	case <-s.done:
		return Subscription{}, ErrServerClosed
	}
	select {
	case resp := <-req.reply:
		return resp.sub, nil
	case <-ctx.Done():
		return Subscription{}, ctx.Err()
	case <-s.done:
		return Subscription{}, ErrServerClosed
	}
}

func (s *Server) Unsubscribe(ctx context.Context, id ClientID) error {
	req := unsubscribeReq{id: id, reply: make(chan struct{}, 1)}
	select {
	case s.unsubscribeCh <- req:
	case <-ctx.Done():
		return ctx.Err()
	case <-s.done:
		return ErrServerClosed
	}
	select {
	case <-req.reply:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-s.done:
		return ErrServerClosed
	}
}

func (s *Server) Submit(ctx context.Context, op Operation) (CommittedOperation, error) {
	req := submitReq{op: op, reply: make(chan submitResp, 1)}
	select {
	case s.submitCh <- req:
	case <-ctx.Done():
		return CommittedOperation{}, ctx.Err()
	case <-s.done:
		return CommittedOperation{}, ErrServerClosed
	}
	select {
	case resp := <-req.reply:
		return resp.committed, resp.err
	case <-ctx.Done():
		return CommittedOperation{}, ctx.Err()
	case <-s.done:
		return CommittedOperation{}, ErrServerClosed
	}
}

func (s *Server) Snapshot(ctx context.Context) ([]rune, uint64, error) {
	req := snapshotReq{reply: make(chan snapshotResp, 1)}
	select {
	case s.snapshotCh <- req:
	case <-ctx.Done():
		return nil, 0, ctx.Err()
	case <-s.done:
		return nil, 0, ErrServerClosed
	}
	select {
	case resp := <-req.reply:
		return resp.content, resp.version, nil
	case <-ctx.Done():
		return nil, 0, ctx.Err()
	case <-s.done:
		return nil, 0, ErrServerClosed
	}
}

func (s *Server) handleSubmit(req submitReq) {
	committed, err := s.document.Commit(req.op)
	resp := submitResp{committed: committed, err: err}
	req.reply <- resp
	if err == nil {
		s.broadcast(committed)
	}
}

func (s *Server) handleSubscribe(req subscribeReq) {
	s.nextID += 1
	id := s.nextID
	ch := make(chan CommittedOperation, s.subscriberBufSize)
	s.subscribers[id] = ch
	content, version := s.document.Snapshot()
	sub := Subscription{ClientID: id, Content: content, Version: version, Ops: ch}
	req.reply <- subscribeResp{sub: sub}
}

func (s *Server) handleUnsubscribe(req unsubscribeReq) {
	ch, ok := s.subscribers[req.id]
	if ok {
		delete(s.subscribers, req.id)
		close(ch)
	}
	req.reply <- struct{}{}
}

func (s *Server) handleSnapshot(req snapshotReq) {
	content, version := s.document.Snapshot()
	req.reply <- snapshotResp{content: content, version: version}
}

func (s *Server) broadcast(op CommittedOperation) {
	for id, ch := range s.subscribers {
		if id == op.ID {
			continue
		}
		select {
		case ch <- op:
		default:
			log.Printf("client %d was evicted for being too far behind", id)
			delete(s.subscribers, id)
			close(ch)
		}
	}
}

func (s *Server) shutdown() {
	close(s.done)
	for _, ch := range s.subscribers {
		close(ch)
	}
	clear(s.subscribers)
}
