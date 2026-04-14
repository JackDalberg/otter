package document

import (
	"log"
	"otter/operation"
	"sync"
	"time"
)

type Manager struct {
	content []rune
	buffer  operation.Buffer

	clients    []subscriber
	clientsMux sync.RWMutex

	transformChan   chan operation.Transform
	subscribeChan   chan subscribeRequest
	unsubscribeChan chan unsubscribeRequest
}

type subscriber struct {
	receiveTransformChan <-chan operation.Transform
	sendTransformChan    chan<- operation.Transform
}

type subscribeRequest struct{}

type unsubscribeRequest struct{}

type transformRequest struct {
	transform operation.Transform
	client    subscriber
}

func NewManager(document []rune) *Manager {
	m := &Manager{
		transformChan:   make(chan operation.Transform),
		subscribeChan:   make(chan subscribeRequest),
		unsubscribeChan: make(chan unsubscribeRequest),
	}
	return m
}

// Must be run in a go routine
func (m *Manager) Run() {
	applyTimer := time.NewTicker(300 * time.Millisecond)
	tryShutdownTimer := time.NewTicker(5 * time.Minute)

	// Cleanup
	defer func() {
		applyTimer.Stop()
		tryShutdownTimer.Stop()
		for _, client := range m.clients {
			close(client.sendTransformChan)
		}
	}()

	var err error
RunLoop:
	for {
		select {
		case subRequest, ok := <-m.subscribeChan:
			if !ok {
				log.Println("document.manager subscribe channel closed, shutting down")
				break RunLoop
			}
			err := m.handleSubscribe(subRequest)
			if err != nil {
				log.Println("document.manager error handling subscriber: ", err)
				break RunLoop
			}

		case unsubRequest, ok := <-m.unsubscribeChan:
			if !ok {
				log.Println("document.manager unsubscribe channel closed, shutting down")
				break RunLoop
			}
			_ = unsubRequest

		case transform, ok := <-m.transformChan:
			if !ok {
				log.Println("document.manager transform channel closed, shutting down")
				break RunLoop
			}
			_ = transform

		case <-applyTimer.C:
			_, err = m.buffer.ApplyBuffered(m.content)
			if err != nil {
				log.Println("document.manager error applying buffered transforms: ", err)
				break RunLoop
			}

		case <-tryShutdownTimer.C:
			if len(m.clients) == 0 {
				log.Println("document.manager shutting down due to inactivity")
				break RunLoop
			}
		}
	}
}

func (m *Manager) handleSubscribe(request subscribeRequest) error {
	_ = request
	clientChan := make(chan operation.Transform, 1)
	client := subscriber{
		sendTransformChan:    m.transformChan,
		receiveTransformChan: clientChan,
	}
	m.clients = append(m.clients, client)
	return nil
}

func (m *Manager) handlerTransform(request transformRequest) error {
	sending, err := m.buffer.PushTransform(request.transform)
	if err != nil {
		return err
	}
	for _, client := range m.clients {
		if client == request.client {
			continue
		}
		go func() {
			select {
			case client.sendTransformChan <- sending:
			case <-time.After(500 * time.Millisecond):
				log.Println("document.manager kicking client for taking too long to respond")
				m.removeClient(client)
			}
		}()
	}
	return nil
}

func (m *Manager) removeClient(client subscriber) {
	m.clientsMux.Lock()
	defer m.clientsMux.Unlock()
	for i := range m.clients {
		cur := m.clients[i]
		if cur == client {
			m.clients = append(m.clients[:i], m.clients[i+1:]...)
			close(cur.sendTransformChan)
		}
	}
}
