package config

import "errors"

// CoinsApiConfig holds the configuration for the Coins API client
type CoinsApiConfig struct {
	BaseURL    string
	APIKey     string
	SecretKey  string
	RecvWindow int64 // milliseconds, e.g. 5000
}

// ConfigBuilder provides a builder pattern for creating CoinsApiConfig
type ConfigBuilder struct {
	config CoinsApiConfig
}

// NewConfigBuilder creates a new ConfigBuilder with default values
func NewConfigBuilder() *ConfigBuilder {
	return &ConfigBuilder{
		config: CoinsApiConfig{
			BaseURL:    "https://api.example.com",
			RecvWindow: 5000,
		},
	}
}

// BaseURL sets the base URL for the API
func (b *ConfigBuilder) BaseURL(baseURL string) *ConfigBuilder {
	b.config.BaseURL = baseURL
	return b
}

// APIKey sets the API key
func (b *ConfigBuilder) APIKey(apiKey string) *ConfigBuilder {
	b.config.APIKey = apiKey
	return b
}

// SecretKey sets the secret key
func (b *ConfigBuilder) SecretKey(secretKey string) *ConfigBuilder {
	b.config.SecretKey = secretKey
	return b
}

// RecvWindow sets the receive window in milliseconds
func (b *ConfigBuilder) RecvWindow(recvWindow int64) *ConfigBuilder {
	b.config.RecvWindow = recvWindow
	return b
}

// Build creates the CoinsApiConfig and validates required fields
func (b *ConfigBuilder) Build() (*CoinsApiConfig, error) {
	if b.config.APIKey == "" {
		return nil, errors.New("API key is required")
	}
	if b.config.SecretKey == "" {
		return nil, errors.New("secret key is required")
	}
	return &b.config, nil
}

// GetBaseURL returns the base URL
func (c *CoinsApiConfig) GetBaseURL() string {
	return c.BaseURL
}

// GetAPIKey returns the API key
func (c *CoinsApiConfig) GetAPIKey() string {
	return c.APIKey
}

// GetSecretKey returns the secret key
func (c *CoinsApiConfig) GetSecretKey() string {
	return c.SecretKey
}

// GetRecvWindow returns the receive window in milliseconds
func (c *CoinsApiConfig) GetRecvWindow() int64 {
	return c.RecvWindow
}
