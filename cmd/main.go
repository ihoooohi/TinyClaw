package main

import (
	"bufio"
	"context"
	"fmt"
	"os"

	"github.com/cloudwego/eino/schema"
	"github.com/ihoooohi/TinyClaw/internal/agent"
)

func main() {
	ctx := context.Background()

	a, err := agent.NewAgent()
	if err != nil {
		fmt.Printf("创建 Agent 失败: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("TinyClaw Agent 已启动 (输入 exit 退出)")
	fmt.Println("================")

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("\n你: ")
		input, err := reader.ReadString('\n')
		if err != nil {
			continue
		}

		input = input[:len(input)-1]
		if input == "exit" {
			break
		}

		if input == "" {
			continue
		}

		messages := []*schema.Message{
			{
				Role:    schema.User,
				Content: input,
			},
		}

		msg, err := a.Generate(ctx, messages)
		if err != nil {
			fmt.Printf("调用失败: %v\n", err)
			continue
		}

		fmt.Printf("AI: %s\n", msg.Content)
	}
}
