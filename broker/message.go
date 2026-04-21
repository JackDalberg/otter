package broker

import (
	"otter/operation"
)

type Message[T any] struct {
	Type MessageType `json:"type"`
	Body T           `json:"body"`
}

type MessageType string

const (
	Subscribe   MessageType = "subscribe"
	Unsubscribe MessageType = "unsubscribe"
	Transforms  MessageType = "transforms"
	Correction  MessageType = "correction"
)

type TransformsRequest struct {
	Sender    Client
	Transform operation.Transform
}

type TransformsResponse struct {
	Sender     Client
	Transforms []operation.Transform
}

type SubscribeRequest struct {
	Sender Client
}

type SubscribeResponse struct {
	Sender   Client
	Document []rune
	Version  int
}

type CorrectionResponse struct {
	Sender  Client
	Version int
}
