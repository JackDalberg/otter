package otter

import (
	"context"
	"errors"
	"io"
	"log"
	"os/exec"
)

var ErrRoomClosed = errors.New("room closed")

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

type Room struct {
	document    *Document
	subscribers map[ClientID]chan CommittedOperation
	nextID      ClientID

	submitCh      chan submitReq
	subscribeCh   chan subscribeReq
	unsubscribeCh chan unsubscribeReq
	snapshotCh    chan snapshotReq

	done              chan struct{}
	subscriberBufSize int

	// Bash cmd runner.
	bash  *exec.Cmd
	shIn  io.WriteCloser
	shOut io.ReadCloser
	shErr io.ReadCloser
}

func NewRoom(document *Document) *Room {
	r := &Room{
		document:    document,
		subscribers: make(map[ClientID]chan CommittedOperation),

		submitCh:      make(chan submitReq),
		subscribeCh:   make(chan subscribeReq),
		unsubscribeCh: make(chan unsubscribeReq),
		snapshotCh:    make(chan snapshotReq),

		done:              make(chan struct{}),
		subscriberBufSize: defaultSubscriberBufSize,
	}
	return r
}

func (r *Room) Run(ctx context.Context) {
	bash := exec.CommandContext(ctx, "bash")
	shIn, err := bash.StdinPipe()
	if err != nil {
		panic("error setting up bash: " + err.Error())
	}
	shOut, err := bash.StdoutPipe()
	if err != nil {
		panic("error setting up bash: " + err.Error())
	}
	shErr, err := bash.StderrPipe()
	if err != nil {
		panic("error setting up bash: " + err.Error())
	}
	r.bash = bash
	r.shIn = shIn
	r.shOut = shOut
	r.shErr = shErr
	err = bash.Start()
	if err != nil {
		panic("error setting up bash: " + err.Error())
	}

	defer r.shutdown()
	for {
		select {
		case <-ctx.Done():
			return
		case req := <-r.submitCh:
			r.handleSubmit(req)
		case req := <-r.subscribeCh:
			r.handleSubscribe(req)
		case req := <-r.unsubscribeCh:
			r.handleUnsubscribe(req)
		case req := <-r.snapshotCh:
			r.handleSnapshot(req)
		}
	}
}

func (r *Room) Subscribe(ctx context.Context) (Subscription, error) {
	req := subscribeReq{reply: make(chan subscribeResp, 1)}
	select {
	case r.subscribeCh <- req:
	case <-ctx.Done():
		return Subscription{}, ctx.Err()
	case <-r.done:
		return Subscription{}, ErrRoomClosed
	}
	select {
	case resp := <-req.reply:
		log.Printf("Client %d connected", resp.sub.ClientID)
		return resp.sub, nil
	case <-ctx.Done():
		return Subscription{}, ctx.Err()
	case <-r.done:
		return Subscription{}, ErrRoomClosed
	}
}

func (r *Room) Unsubscribe(ctx context.Context, id ClientID) error {
	req := unsubscribeReq{id: id, reply: make(chan struct{}, 1)}
	select {
	case r.unsubscribeCh <- req:
	case <-ctx.Done():
		return ctx.Err()
	case <-r.done:
		return ErrRoomClosed
	}
	select {
	case <-req.reply:
		log.Printf("Client %d disconnected", id)
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-r.done:
		return ErrRoomClosed
	}
}

func (r *Room) Submit(ctx context.Context, op Operation) (CommittedOperation, error) {
	req := submitReq{op: op, reply: make(chan submitResp, 1)}
	select {
	case r.submitCh <- req:
	case <-ctx.Done():
		return CommittedOperation{}, ctx.Err()
	case <-r.done:
		return CommittedOperation{}, ErrRoomClosed
	}
	select {
	case resp := <-req.reply:
		return resp.committed, resp.err
	case <-ctx.Done():
		return CommittedOperation{}, ctx.Err()
	case <-r.done:
		return CommittedOperation{}, ErrRoomClosed
	}
}

func (r *Room) Snapshot(ctx context.Context) ([]rune, uint64, error) {
	req := snapshotReq{reply: make(chan snapshotResp, 1)}
	select {
	case r.snapshotCh <- req:
	case <-ctx.Done():
		return nil, 0, ctx.Err()
	case <-r.done:
		return nil, 0, ErrRoomClosed
	}
	select {
	case resp := <-req.reply:
		return resp.content, resp.version, nil
	case <-ctx.Done():
		return nil, 0, ctx.Err()
	case <-r.done:
		return nil, 0, ErrRoomClosed
	}
}

func (r *Room) handleSubmit(req submitReq) {
	committed, err := r.document.Commit(req.op)
	resp := submitResp{committed: committed, err: err}
	req.reply <- resp
	if err == nil {
		r.broadcast(committed)
	}
}

func (r *Room) handleSubscribe(req subscribeReq) {
	r.nextID += 1
	id := r.nextID
	ch := make(chan CommittedOperation, r.subscriberBufSize)
	r.subscribers[id] = ch
	content, version := r.document.Snapshot()
	sub := Subscription{ClientID: id, Content: content, Version: version, Ops: ch}
	req.reply <- subscribeResp{sub: sub}
}

func (r *Room) handleUnsubscribe(req unsubscribeReq) {
	ch, ok := r.subscribers[req.id]
	if ok {
		delete(r.subscribers, req.id)
		close(ch)
	}
	req.reply <- struct{}{}
}

func (r *Room) handleSnapshot(req snapshotReq) {
	content, version := r.document.Snapshot()
	req.reply <- snapshotResp{content: content, version: version}
}

func (r *Room) broadcast(op CommittedOperation) {
	for id, ch := range r.subscribers {
		if id == op.ID {
			continue
		}
		select {
		case ch <- op:
		default:
			log.Printf("client %d war evicted for being too far behind", id)
			delete(r.subscribers, id)
			close(ch)
		}
	}
}

func (r *Room) shutdown() {
	if r.bash != nil {
		r.bash.Cancel()
	}
	close(r.done)
	for _, ch := range r.subscribers {
		close(ch)
	}
	clear(r.subscribers)
}
