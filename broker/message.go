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
)

// type Client struct {
// 	Conn *websocket.Conn
// }

type TransformRequest struct {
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
	Receiver Client
	Document []rune
}

type CorrectionResponse struct {
	Receiver Client
	Version  int
}
