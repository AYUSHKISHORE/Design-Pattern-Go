package main

import (
	"fmt"
	"time"
)

type HTTPClient struct {
	BaseURL       string
	Timeout       time.Duration
	MaxRetries    int
	EnableTracing bool
	EnableTLS     bool
}

// This is kind of builder (HTTPClientBuilder) and it builds the final product (HTTPClient)
type HTTPClientBuilder struct {
	client HTTPClient
}

func NewHTTPClientBuilder() *HTTPClientBuilder {
	return &HTTPClientBuilder{
		client: HTTPClient{
			Timeout:    5 * time.Second,
			MaxRetries: 3,
			EnableTLS:  true,
		},
	}
}

func (b *HTTPClientBuilder) SetBaseURL(url string) *HTTPClientBuilder {
	b.client.BaseURL = url
	return b
}

func (b *HTTPClientBuilder) SetTimeout(timeout time.Duration) *HTTPClientBuilder {
	b.client.Timeout = timeout
	return b
}

func (b *HTTPClientBuilder) SetMaxRetries(retries int) *HTTPClientBuilder {
	b.client.MaxRetries = retries
	return b
}

func (b *HTTPClientBuilder) EnableTracing() *HTTPClientBuilder {
	b.client.EnableTracing = true
	return b
}

func (b *HTTPClientBuilder) DisableTLS() *HTTPClientBuilder {
	b.client.EnableTLS = false
	return b
}

func (b *HTTPClientBuilder) Build() (*HTTPClient, error) {
	if b.client.BaseURL == "" {
		return nil, fmt.Errorf("base URL is required")
	}
	return &b.client, nil
}

func main() {
	client, err := NewHTTPClientBuilder().
		SetBaseURL("https://api.example.com").
		SetTimeout(10 * time.Second).
		SetMaxRetries(5).
		EnableTracing().
		Build()

	if err != nil {
		panic(err)
	}

	fmt.Printf("%+v\n", *client)
}
