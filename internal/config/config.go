package config

import (
	"fmt"
	"os"
)

type Config struct {
	Provider ProviderConfig `json:"provider"`
	Agent    AgentConfig    `json:"agent"`
}

type ProviderConfig struct {
	Type      string `json:"type"`      // "anthropic" (默认), "openai", "ollama"
	APIKey    string `json:"apiKey"`    // API 密钥
	BaseURL   string `json:"baseUrl"`   // 自定义 API 地址
	Model     string `json:"model"`     // 模型名称
	MaxTokens int    `json:"maxTokens"` // 最大 token 数
}

type AgentConfig struct {
	Workspace         string  `json:"workspace"`         // 工作目录
	Model             string  `json:"model"`             // 模型名称
	MaxTokens         int     `json:"maxTokens"`         // 最大 token 数
	Temperature       float64 `json:"temperature"`       // 温度参数
	MaxToolIterations int     `json:"maxToolIterations"` // 最大工具调用次数
	SystemPrompt      string  `json:"systemPrompt"`      // 系统提示词路径
	ContextWindow     int     `json:"contextWindow"`     // 上下文窗口大小
}

func LoadConfig() (*Config, error) {
    apiKey := os.Getenv("TINYCLAW_API_KEY")
    if apiKey == "" {
        return nil, fmt.Errorf("API key not set")
    }
	
	baseURL := os.Getenv("TINYCLAW_BASE_URL")
	if baseURL == "" {
		return nil, fmt.Errorf("base URL not set")
	}
    
    cfg := &Config{
        Provider: ProviderConfig{
            Type:    "openai",
            APIKey:  apiKey,
            BaseURL: baseURL,
            Model:   "MiniMax-2.5",
        },
    }
    return cfg, nil
}




