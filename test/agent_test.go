package test

import (
	"context"
	"fmt"
	"testing"

	"github.com/cloudwego/eino/schema"
	"github.com/ihoooohi/TinyClaw/internal/agent"
)

func TestAgent(t *testing.T) {
	ctx := context.Background()

	a, err := agent.NewAgent()
	if err != nil {
		t.Fatalf("创建 Agent 失败: %v", err)
	}

	messages := []*schema.Message{
		{
			Role:    schema.User,
			Content: "你好，请介绍一下自己",
		},
	}

	msg, err := a.Generate(ctx, messages)
	if err != nil {
		t.Fatalf("调用失败: %v", err)
	}

	fmt.Println("AI 回复:")
	fmt.Println(msg.Content)
}

func TestAgentWithTool(t *testing.T) {
	ctx := context.Background()

	a, err := agent.NewAgent()
	if err != nil {
		t.Fatalf("创建 Agent 失败: %v", err)
	}

	messages := []*schema.Message{
		{
			Role:    schema.User,
			Content: "请执行命令: ls -la",
		},
	}

	msg, err := a.Generate(ctx, messages)
	if err != nil {
		t.Fatalf("调用失败: %v", err)
	}

	fmt.Println("AI 回复:")
	fmt.Println(msg.Content)
}

func TestAgentListFiles(t *testing.T) {
	ctx := context.Background()

	a, err := agent.NewAgent()
	if err != nil {
		t.Fatalf("创建 Agent 失败: %v", err)
	}

	messages := []*schema.Message{
		{
			Role:    schema.User,
			Content: "查看当前目录下有几个文件",
		},
	}

	msg, err := a.Generate(ctx, messages)
	if err != nil {
		t.Fatalf("调用失败: %v", err)
	}

	fmt.Println("AI 回复:")
	fmt.Println(msg.Content)
}
