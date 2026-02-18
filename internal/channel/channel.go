package channel

import (
	"context"
	"time"
)

type Channel interface {
	Name() string
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
	Send(ctx context.Context, msg OutboundMessage) error
}

type InboundMessage struct {
	Channel   string
	SenderID  string
	ChatID    string
	Content   string
	Timestamp time.Time
	Metadata  map[string]any
}

type OutboundMessage struct {
	ChatID  string
	Content string
}

type MessageHandler func(ctx context.Context, msg InboundMessage)
