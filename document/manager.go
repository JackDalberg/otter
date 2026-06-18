package document

import (
	"errors"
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
	CorrectionOut chan<- broker.CorrectionResponse
}

func NewManager(document []rune, broker broker.Broker) *Manager {
	m := &Manager{
		content: document,
		buffer:  operation.NewBuffer(len(document)),

		TransformIn:   broker.TransformIn,
		TransformsOut: broker.TransformsOut,
		SubscribeIn:   broker.SubscribeIn,
		SubscribeOut:  broker.SubscribeOut,
		CorrectionOut: broker.CorrectionOut,
	}
	go m.run()
	return m
}

// Must be run in a go routine
func (m *Manager) run() {
	applyTimer := time.NewTicker(300 * time.Millisecond)
	tryShutdownTimer := time.NewTicker(5 * time.Minute)

	// Cleanup
	defer func() {
		applyTimer.Stop()
		tryShutdownTimer.Stop()
	}()

	var err error
	for {
		select {
		case subreq, ok := <-m.SubscribeIn:
			if !ok {
				_ = err
				return
			}
			err = m.handleSubscriber(subreq)

		case treq, ok := <-m.TransformIn:
			if !ok {
				log.Println("document.manager transform channel closed, shutting down")
				return
			}
			log.Printf("got a transform request from client %+v\n", treq)
			err = m.handleTransform(treq)
			if err != nil {
				panic(err)
			}
		}
	}
}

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
		return errors.New("unable to send transform to broker from manager")
	}
	correction := broker.CorrectionResponse{
		Sender:  req.Sender,
		Version: m.buffer.Version(),
	}
	select {
	case m.CorrectionOut <- correction:
	default:
		return errors.New("unable to send correction to broker from manager")
	}
	return nil
}

func (m *Manager) handleSubscriber(req broker.SubscribeRequest) error {
	select {
	case m.SubscribeOut <- broker.SubscribeResponse{
		Sender:   req.Sender,
		Document: m.content,
		Version:  1,
	}:
		log.Println("handled subscriber")
	default:
		return errors.New("failed to handle subscriber")
	}
	return nil
}
