package otter

type MessageType string

const (
	MessageSubscribe   MessageType = "subscribe"
	MessageUnsubscribe MessageType = "unsubscribe"
	MessageOperations  MessageType = "operations"
	MessageAck         MessageType = "ack"
	// If client gets too far out of date.
	MessageSnapshot MessageType = "snapshot"
	MessageError    MessageType = "error"
)

type Message[T any] struct {
	Type          MessageType `json:"type"`
	ServerVersion uint64      `json:"server_version"`
	Body          T           `json:"body"`
}
