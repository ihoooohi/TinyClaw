package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/ihoooohi/TinyClaw/internal/agent"
	"github.com/ihoooohi/TinyClaw/internal/channel"
	"github.com/ihoooohi/TinyClaw/internal/gateway"
)

func main() {
	appID := os.Getenv("FEISHU_APP_ID")
	appSecret := os.Getenv("FEISHU_APP_SECRET")

	if appID == "" || appSecret == "" {
		fmt.Println("Error: FEISHU_APP_ID and FEISHU_APP_SECRET must be set")
		fmt.Println("\nUsage:")
		fmt.Println("  export FEISHU_APP_ID=your_app_id")
		fmt.Println("  export FEISHU_APP_SECRET=your_app_secret")
		fmt.Println("  go run ./cmd/feishu_gateway_test")
		os.Exit(1)
	}

	fmt.Println("Creating agent...")
	a, err := agent.NewAgent()
	if err != nil {
		fmt.Printf("Failed to create agent: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Agent created successfully")

	config := channel.FeishuConfig{
		AppID:     appID,
		AppSecret: appSecret,
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ch := channel.NewFeishuChannel(config, nil)

	gw := gateway.NewGateway(a, ch)

	ch.SetHandler(func(ctx context.Context, msg channel.InboundMessage) {
		gw.OnMessage(ctx, msg)
	})

	if err := ch.Start(ctx); err != nil {
		fmt.Printf("Failed to start feishu channel: %v\n", err)
		os.Exit(1)
	}
	defer ch.Stop(ctx)

	fmt.Println("Feishu gateway started, waiting for messages...")
	fmt.Println("Press Ctrl+C to stop")

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	fmt.Println("\nShutting down...")
}
