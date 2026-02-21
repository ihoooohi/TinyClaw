package gateway

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino/flow/agent/react"
	"github.com/cloudwego/eino/schema"
	"github.com/ihoooohi/TinyClaw/internal/channel"
)

type Sender interface {
	Send(ctx context.Context, msg channel.OutboundMessage) error
}

type Gateway struct {
	agent  *react.Agent
	sender Sender
}

func NewGateway(agent *react.Agent, sender Sender) *Gateway {
	return &Gateway{
		agent:  agent,
		sender: sender,
	}
}

func (g *Gateway) OnMessage(ctx context.Context, msg channel.InboundMessage) {
	fmt.Printf("[gateway] received message from %s: %s\n", msg.SenderID, msg.Content)

	messages := []*schema.Message{
		{
			Role:    schema.User,
			Content: msg.Content,
		},
	}

	reply, err := g.agent.Generate(ctx, messages)
	if err != nil {
		fmt.Printf("[gateway] agent generate error: %v\n", err)
		g.sendError(ctx, msg.ChatID, "处理消息时出错，请稍后重试")
		return
	}

	fmt.Printf("[gateway] agent reply: %s\n", reply.Content)

	err = g.sender.Send(ctx, channel.OutboundMessage{
		ChatID:  msg.ChatID,
		Content: reply.Content,
	})
	if err != nil {
		fmt.Printf("[gateway] send error: %v\n", err)
	}
}

func (g *Gateway) sendError(ctx context.Context, chatID, errMsg string) {
	err := g.sender.Send(ctx, channel.OutboundMessage{
		ChatID:  chatID,
		Content: errMsg,
	})
	if err != nil {
		fmt.Printf("[gateway] send error message failed: %v\n", err)
	}
}
