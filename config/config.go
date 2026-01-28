package config

import (
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	// App settings
	AppName      string `mapstructure:"APP_NAME"`
	AppEnv       string `mapstructure:"APP_ENV"`
	AppPort      string `mapstructure:"APP_PORT"`
	AppDebug     bool   `mapstructure:"APP_DEBUG"`
	ReadTimeout  int    `mapstructure:"APP_READ_TIMEOUT"`
	WriteTimeout int    `mapstructure:"APP_WRITE_TIMEOUT"`

	// Database settings
	DatabaseURL    string `mapstructure:"DATABASE_URL"`
	MigrationsPath string `mapstructure:"MIGRATIONS_PATH"`

	// Token settings (Sanctum-like)
	TokenHashKey    string        `mapstructure:"TOKEN_HASH_KEY"`
	TokenExpiration time.Duration `mapstructure:"TOKEN_EXPIRATION"`

	// CORS
	AllowedOrigins string `mapstructure:"ALLOWED_ORIGINS"`

	// Redis settings
	RedisHost     string `mapstructure:"REDIS_HOST"`
	RedisPort     string `mapstructure:"REDIS_PORT"`
	RedisPassword string `mapstructure:"REDIS_PASSWORD"`
	RedisDB       int    `mapstructure:"REDIS_DB"`

	// Minio settings
	MinioEndpoint        string `mapstructure:"MINIO_ENDPOINT"`
	MinioAccessKeyID     string `mapstructure:"MINIO_ACCESS_KEY_ID"`
	MinioSecretAccessKey string `mapstructure:"MINIO_SECRET_ACCESS_KEY"`
	MinioBucketName      string `mapstructure:"MINIO_BUCKET_NAME"`
	MinioUseSSL          bool   `mapstructure:"MINIO_USE_SSL"`
	MinioRegion          string `mapstructure:"MINIO_REGION"`
}

func LoadConfig(path string) (*Config, error) {
	viper.AddConfigPath(path)
	viper.SetConfigName("app")
	viper.SetConfigType("env")

	// Set defaults
	viper.SetDefault("APP_NAME", "Go Fiber Starter")
	viper.SetDefault("APP_ENV", "development")
	viper.SetDefault("APP_PORT", "3000")
	viper.SetDefault("APP_DEBUG", true)
	viper.SetDefault("APP_READ_TIMEOUT", 30)
	viper.SetDefault("APP_WRITE_TIMEOUT", 30)
	viper.SetDefault("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/go_fiber_starter?sslmode=disable")
	viper.SetDefault("MIGRATIONS_PATH", "file://internal/database/migrations")
	viper.SetDefault("TOKEN_HASH_KEY", "your-secret-key-change-in-production")
	viper.SetDefault("TOKEN_EXPIRATION", 24*time.Hour*7) // 7 days
	viper.SetDefault("ALLOWED_ORIGINS", "*")

	// Redis defaults
	viper.SetDefault("REDIS_HOST", "localhost")
	viper.SetDefault("REDIS_PORT", "6379")
	viper.SetDefault("REDIS_PASSWORD", "")
	viper.SetDefault("REDIS_DB", 0)

	// Minio defaults
	viper.SetDefault("MINIO_ENDPOINT", "localhost:9000")
	viper.SetDefault("MINIO_ACCESS_KEY_ID", "minioadmin")
	viper.SetDefault("MINIO_SECRET_ACCESS_KEY", "minioadmin")
	viper.SetDefault("MINIO_BUCKET_NAME", "uploads")
	viper.SetDefault("MINIO_USE_SSL", false)
	viper.SetDefault("MINIO_REGION", "us-east-1")

	// Read from environment variables
	viper.AutomaticEnv()

	// Try to read config file (optional)
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, err
		}
		// Config file not found, will use env vars and defaults
	}

	config := &Config{}
	if err := viper.Unmarshal(config); err != nil {
		return nil, err
	}

	return config, nil
}

func (c *Config) IsDevelopment() bool {
	return c.AppEnv == "development"
}

func (c *Config) IsProduction() bool {
	return c.AppEnv == "production"
}

func (c *Config) RedisAddr() string {
	return c.RedisHost + ":" + c.RedisPort
}
