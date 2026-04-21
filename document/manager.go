package document

import (
	"log"
	"otter/broker"
	"otter/operation"
	"time"
)

type Manager struct {
	content []rune
	buffer  *operation.Buffer

	TransformIn   <-chan broker.TransformsRequest
	TransformsOut chan<- broker.TransformsResponse
	SubscribeIn   <-chan broker.SubscribeRequest
	SubscribeOut  chan<- broker.SubscribeResponse
}

func NewManager(document []rune, broker broker.Broker) *Manager {
	m := &Manager{
		content: document,
		buffer:  operation.NewBuffer(len(document)),

		TransformIn:   broker.TransformIn,
		TransformsOut: broker.TransformsOut,
		SubscribeIn:   broker.SubscribeIn,
		SubscribeOut:  broker.SubscribeOut,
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
	}()

	var err error
RunLoop:
	for {
		select {
		case subreq, ok := <-m.SubscribeIn:
			_ = m.handleSubscriber(subreq)
			if !ok {
				_ = err
				break RunLoop
			}
			// case treq, ok := <-m.TransformIn:
			// 	if !ok {
			// 		log.Println("document.manager transform channel closed, shutting down")
			// 		break RunLoop
			// 	}
			// 	err := m.handleTransform(treq)
			// 	if err != nil {
			// 		log.Println("document.manager error handling transform request:", err)
			// 		break RunLoop
			// 	}

			// case <-applyTimer.C:
			// 	_, err = m.buffer.ApplyBuffered(m.content)
			// 	if err != nil {
			// 		log.Println("document.manager error applying buffered transforms: ", err)
			// 		break RunLoop
			// 	}

			// case <-tryShutdownTimer.C:
			// 	if len(m.clients) == 0 {
			// 		log.Println("document.manager shutting down due to inactivity")
			// 		break RunLoop
			// 	}
		}
	}
}

// func (m *Manager) handleSubscribe(request subscribeRequest) error {
// 	clientChan := make(chan operation.Transform, 1)
// 	client := subscriber{
// 		sendTransformChan:    m.TransformChan,
// 		receiveTransformChan: clientChan,
// 	}
// 	m.clients = append(m.clients, client)
// 	return nil
// }

func (m *Manager) handleTransform(req broker.TransformsRequest) error {
	sending, err := m.buffer.PushTransform(req.Transform)
	if err != nil {
		return err
	}
	resp := broker.TransformsResponse{
		Sender:     req.Sender,
		Transforms: []operation.Transform{sending},
	}
	select {
	case m.TransformsOut <- resp:
	default:
		log.Println("Unable to send transform to broker from manager")
	}
	// for _, client := range m.clients {
	// 	if client == request.client {
	// 		continue
	// 	}
	// 	go func() {
	// 		select {
	// 		case client.sendTransformChan <- sending:
	// 		case <-time.After(500 * time.Millisecond):
	// 			log.Println("document.manager kicking client for taking too long to respond")
	// 			m.removeClient(client)
	// 		}
	// 	}()
	// }
	return nil
}

func (m *Manager) handleSubscriber(req broker.SubscribeRequest) error {
	select {
	case m.SubscribeOut <- broker.SubscribeResponse{
		Sender:   req.Sender,
		Document: []rune("document from the server that is entirely generated from the server"),
		Version:  1,
	}:
		log.Println("handled subscriber")
	default:
		log.Println("failed to handle subscriber")
	}
	return nil
}
