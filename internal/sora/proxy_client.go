package sora

import (
	"net/http"
	"net/url"
	"time"
)

// ProxyConfig holds proxy configuration
type ProxyConfig struct {
	UseProxy  bool
	ProxyURL  string // Format: "http://VPS_IP:PORT" or "socks5://VPS_IP:PORT"
}

// NewClientWithProxy creates a new Sora API client with proxy support
func NewClientWithProxy(apiKey string, proxyConfig *ProxyConfig) *Client {
	client := &Client{
		apiKey:  apiKey,
		baseURL: "https://api.openai.com/v1",
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}

	// Configure proxy if enabled
	if proxyConfig != nil && proxyConfig.UseProxy && proxyConfig.ProxyURL != "" {
		proxyURL, err := url.Parse(proxyConfig.ProxyURL)
		if err == nil {
			client.httpClient = &http.Client{
				Timeout: 30 * time.Second,
				Transport: &http.Transport{
					Proxy: http.ProxyURL(proxyURL),
				},
			}
		}
	}

	return client
}

// SetProxy updates the proxy configuration for existing client
func (c *Client) SetProxy(proxyURL string) error {
	if proxyURL == "" {
		// Reset to no proxy
		c.httpClient = &http.Client{
			Timeout: 30 * time.Second,
		}
		return nil
	}

	parsedURL, err := url.Parse(proxyURL)
	if err != nil {
		return err
	}

	c.httpClient = &http.Client{
		Timeout: 30 * time.Second,
		Transport: &http.Transport{
			Proxy: http.ProxyURL(parsedURL),
		},
	}

	return nil
}
