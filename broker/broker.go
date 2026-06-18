package broker

import (
	"log"
	"sync"

	"github.com/gorilla/websocket"
)

// Handles all message passing between client and server.
// Defines how to send and recieve messages with inbound from
// clients and outbound from server.
type Broker struct {
	clients []Client

	// One transform at a time from clients
	TransformIn chan TransformsRequest
	// Many transforms at a time to clients
	TransformsOut chan TransformsResponse

	SubscribeIn  chan SubscribeRequest
	SubscribeOut chan SubscribeResponse

	CorrectionOut chan CorrectionResponse
}

type Client interface {
	WriteJSON(data any) error
	// Returns true when the client is the same (impl specific)
	Is(other Client) bool
}

type WebsocketClient struct {
	Conn *websocket.Conn
}

func (w *WebsocketClient) WriteJSON(data any) error {
	return w.Conn.WriteJSON(data)
}

func (w *WebsocketClient) Is(other Client) bool {
	otherWS, ok := other.(*WebsocketClient)
	if !ok {
		return false
	}
	return otherWS.Conn == w.Conn
}

func New() *Broker {
	b := &Broker{
		TransformIn:   make(chan TransformsRequest, 1),
		TransformsOut: make(chan TransformsResponse, 1),

		SubscribeIn:  make(chan SubscribeRequest, 1),
		SubscribeOut: make(chan SubscribeResponse, 1),

		CorrectionOut: make(chan CorrectionResponse, 1),
	}
	go b.run()
	return b
}

// TODO: Handle failure adding client.
func (b *Broker) AddClient(c Client) {
	b.clients = append(b.clients, c)
}

// Must be run in its own goroutine.
func (b *Broker) run() {
	for {
		select {
		case tresp, ok := <-b.TransformsOut:
			log.Printf("Sending transforms to client %+v\n", tresp)
			if !ok {
				log.Fatalf("broker.TransformsOut closed unexpectedly")
			}
			err := b.sendTransforms(tresp)
			if err != nil {
				log.Fatalf("error sending transforms out to clients: %v", err)
			}

		case subresp, ok := <-b.SubscribeOut:
			if !ok {
				log.Fatalf("broker.SubscribeOut closed unexpectedly")
			}
			err := b.sendSubscription(subresp)
			if err != nil {
				log.Fatalf("error sending subscription to client: %v", err)
			}

		case corresp, ok := <-b.CorrectionOut:
			log.Printf("sending correction to client %+v\n", corresp)
			if !ok {
				panic("correction chan unexpectedly closed")
			}
			err := b.sendCorrection(corresp)
			if err != nil {
				panic(err)
			}
		}
	}
}

func (b *Broker) sendTransforms(tresp TransformsResponse) error {
	errChan := make(chan error)
	var wg sync.WaitGroup
	for _, client := range b.clients {
		if client == tresp.Sender {
			continue
		}
		wg.Go(func() {
			// TODO: Make this correct.
			err := client.WriteJSON(tresp.Transforms)
			if err != nil {
				select {
				case errChan <- err:
				default:
				}
			}
		})
	}
	wg.Wait()
	select {
	case err := <-errChan:
		return err
	default:
		return nil
	}
}

type subResponse struct {
	Document string `json:"document"`
	Version  int    `json:"version"`
}

func (b *Broker) sendSubscription(resp SubscribeResponse) error {
	resp.Sender.WriteJSON(
		Message[subResponse]{
			Type: Subscribe,
			Body: subResponse{
				Document: string(resp.Document),
				Version:  resp.Version,
			},
		},
	)
	return nil
}

type correction struct {
	Version int `json:"version"`
}

func (b *Broker) sendCorrection(resp CorrectionResponse) error {
	resp.Sender.WriteJSON(
		Message[correction]{
			Type: Correction,
			Body: correction{
				Version: resp.Version,
			},
		},
	)
	return nil
}
