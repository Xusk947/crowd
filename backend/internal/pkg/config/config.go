package config

import (
	"context"
	"github.com/joho/godotenv"
	"github.com/sethvargo/go-envconfig"
	"go.uber.org/fx"
	"sync"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Auth     Auth
	S3       S3
	Redis    RedisConfig
	MCP      MCPConfig
	OpenAI   OpenAIConfig
	X402     X402Config
}

type ServerConfig struct {
	Host         string `env:"HOST,default=localhost:8000"`
	FrontendHost string `env:"FRONTEND_HOST,default=localhost:3000"`
	Production   bool   `env:"PRODUCTION,default=false"`
}

type MCPConfig struct {
	Host             string `env:"MCP_HOST,default=localhost:8090"`
	Endpoint         string `env:"MCP_ENDPOINT,default=/mcp"`
	StateLess        bool   `env:"MCP_STATELESS,default=false"`
	DisableStreaming bool   `env:"MCP_DISABLE_STREAMING,default=false"`
	HeartbeatSeconds int    `env:"MCP_HEARTBEAT_SECONDS,default=0"`
}

type DatabaseConfig struct {
	DataBaseUrl string `env:"DATABASE_URL,default=postgresql://postgres:postgres@localhost:5432/postgres?sslmode=disable"`
}

type Auth struct {
	JWTSecret string `env:"JWT_SECRET,default=secret"`
}

type S3 struct {
	URL string `env:"S3_URL"`
}

type RedisConfig struct {
	Address  string `env:"REDIS_ADDRESS,default=localhost:6379"`
	Password string `env:"REDIS_PASSWORD,default="`
	DB       int    `env:"REDIS_DB,default=0"`
}

type OpenAIConfig struct {
	APIKey string `env:"OPENAI_API_KEY,required"`
	Model  string `env:"OPENAI_EMBEDDING_MODEL,default=text-embedding-ada-002"`
}

type X402Config struct {
	Enabled           bool   `env:"X402_ENABLED,default=true"`
	FacilitatorURL    string `env:"X402_FACILITATOR_URL,default=https://facilitator.payai.network"`
	Asset             string `env:"X402_ASSET,default=EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v"`
	MaxTimeoutSeconds int    `env:"X402_MAX_TIMEOUT_SECONDS,default=60"`
}

var (
	once sync.Once
)

func NewConfig() *Config {
	var cfg Config

	once.Do(func() {
		_ = godotenv.Load()

		if err := envconfig.Process(context.Background(), &cfg); err != nil {
			panic(err)
		}
	})

	return &cfg
}

var Module = fx.Module(
	"config", fx.Provide(NewConfig),
)
