package agent

import (
	"context"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
	"github.com/ihoooohi/TinyClaw/internal/config"
)

type Agent struct {
	chatModel *openai.ChatModel
	model     string
}

func NewAgent() (*Agent, error) {
	ctx := context.Background()

	cfg, err := config.LoadConfig()
	if err != nil {
		return nil, err
	}

	chatModel, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{
		Model:   cfg.Provider.Model,
		APIKey:  cfg.Provider.APIKey,
		BaseURL: cfg.Provider.BaseURL,
	})
	if err != nil {
		return nil, err
	}

	return &Agent{
		chatModel: chatModel,
		model:     cfg.Provider.Model,
	}, nil
}

//Chat Function
func (a *Agent) Chat(ctx context.Context, content string) (*schema.StreamReader[*schema.Message], error) {
	messages := []*schema.Message{
		{
			Role:    schema.User,
			Content: content,
		},
	}

	return a.chatModel.Stream(ctx, messages, model.WithModel(a.model))
}
