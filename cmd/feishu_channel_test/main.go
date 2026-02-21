package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ihoooohi/TinyClaw/internal/channel"
)

func main() {
	appID := os.Getenv("FEISHU_APP_ID")
	appSecret := os.Getenv("FEISHU_APP_SECRET")

	if appID == "" || appSecret == "" {
		fmt.Println("Error: FEISHU_APP_ID and FEISHU_APP_SECRET must be set")
		fmt.Println("\nUsage:")
		fmt.Println("  export FEISHU_APP_ID=your_app_id")
		fmt.Println("  export FEISHU_APP_SECRET=your_app_secret")
		fmt.Println("  go run ./cmd/feishu_channel_test")
		os.Exit(1)
	}

	config := channel.FeishuConfig{
		AppID:     appID,
		AppSecret: appSecret,
	}

	ch := channel.NewFeishuChannel(config, func(ctx context.Context, msg channel.InboundMessage) {
		fmt.Printf("\n========== 收到消息 ==========\n")
		fmt.Printf("Channel:   %s\n", msg.Channel)
		fmt.Printf("SenderID:  %s\n", msg.SenderID)
		fmt.Printf("ChatID:    %s\n", msg.ChatID)
		fmt.Printf("Content:   %s\n", msg.Content)
		fmt.Printf("Timestamp: %s\n", msg.Timestamp.Format(time.RFC3339))
		fmt.Printf("Metadata:  %v\n", msg.Metadata)
		fmt.Printf("==============================\n\n")
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := ch.Start(ctx); err != nil {
		fmt.Printf("Failed to start feishu channel: %v\n", err)
		os.Exit(1)
	}
	defer ch.Stop(ctx)

	fmt.Println("Feishu channel started, waiting for messages...")
	fmt.Println("Press Ctrl+C to stop")

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	fmt.Println("\nShutting down...")
}
