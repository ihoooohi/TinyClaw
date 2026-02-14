package test

import (
	"context"
	"fmt"
	"testing"

	"github.com/ihoooohi/TinyClaw/internal/agent"
)

func TestAgent(t *testing.T) {
	ctx := context.Background()

	a, err := agent.NewAgent()
	if err != nil {
		t.Fatalf("创建 Agent 失败: %v", err)
	}

	stream, err := a.Chat(ctx, "你好，请介绍一下自己")
	if err != nil {
		t.Fatalf("调用失败: %v", err)
	}

	fmt.Println("AI 回复:")
	for {
		chunk, err := stream.Recv()
		if err != nil {
			break
		}
		fmt.Print(chunk.Content)
	}
	fmt.Println()
}
