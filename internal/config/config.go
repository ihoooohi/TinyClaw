package config

import (
	"fmt"
	"os"
)

type Config struct {
	Provider ProviderConfig 
}

type ProviderConfig struct {
	Type      string       // "anthropic" (默认), "openai", "ollama"
	APIKey    string     // API 密钥
	BaseURL   string    // 自定义 API 地址
	Model     string      // 模型名称
	MaxTokens int     // 最大 token 数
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
            Model:   "MiniMax-M2.5",
        },
    }
    return cfg, nil
}




