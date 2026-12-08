package otter

import "encoding/json"

type MessageType string

const (
	MessageSubscribe   MessageType = "subscribe"
	MessageUnsubscribe MessageType = "unsubscribe"
	MessageOperation   MessageType = "operation"
	MessageAck         MessageType = "ack"
	// If client gets too far out of date.
	MessageSnapshot MessageType = "snapshot"
	MessageError    MessageType = "error"
)

type Message[T any] struct {
	Type MessageType `json:"type"`
	Body T           `json:"body"`
}

type IncomingMessage struct {
	Type MessageType     `json:"type"`
	Body json.RawMessage `json:"body"`
}

type SnapshotPayload struct {
	ClientID ClientID `json:"client_id"`
	Content  string   `json:"content"`
	Version  uint64   `json:"version"`
}

type ErrorPayload struct {
	Message string `json:"message"`
}
