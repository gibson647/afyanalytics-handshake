package handshake

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type RequestError struct {
	Message    string
	StatusCode int
}

func (e *RequestError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	if e.StatusCode != 0 {
		return fmt.Sprintf("upstream request failed with status %d", e.StatusCode)
	}
	return "upstream request failed"
}

type Client struct {
	BaseURL    string
	HTTPClient *http.Client
}

func NewClient(baseURL string) *Client {
	return &Client{
		BaseURL: baseURL,
		HTTPClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

type InitiateHandshakeRequest struct {
	PlatformName   string `json:"platform_name"`
	PlatformKey    string `json:"platform_key"`
	PlatformSecret string `json:"platform_secret"`
	CallbackURL    string `json:"callback_url"`
}

type InitiateHandshakeResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    struct {
		HandshakeToken   string `json:"handshake_token"`
		ExpiresAt        string `json:"expires_at"`
		ExpiresInSeconds int    `json:"expires_in_seconds"`
		NextStep         string `json:"next_step"`
	} `json:"data"`
}

type CompleteHandshakeRequest struct {
	HandshakeToken string `json:"handshake_token"`
	PlatformKey    string `json:"platform_key"`
}

type CompleteHandshakeResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    struct {
		AccessToken      string `json:"access_token"`
		RefreshToken     string `json:"refresh_token"`
		TokenType        string `json:"token_type"`
		ExpiresAt        string `json:"expires_at"`
		ExpiresInSeconds int    `json:"expires_in_seconds"`
		PlatformName     string `json:"platform_name"`
	} `json:"data"`
}

func (c *Client) InitiateHandshake(ctx context.Context, reqBody InitiateHandshakeRequest) (*InitiateHandshakeResponse, error) {
	url := c.BaseURL + "/initiate-handshake"

	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var out InitiateHandshakeResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		return nil, &RequestError{
			Message:    out.Message,
			StatusCode: resp.StatusCode,
		}
	}

	if !out.Success {
		return nil, &RequestError{
			Message:    out.Message,
			StatusCode: resp.StatusCode,
		}
	}

	return &out, nil
}

func (c *Client) CompleteHandshake(ctx context.Context, reqBody CompleteHandshakeRequest) (*CompleteHandshakeResponse, error) {
	url := c.BaseURL + "/complete-handshake"

	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var out CompleteHandshakeResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		return nil, &RequestError{
			Message:    out.Message,
			StatusCode: resp.StatusCode,
		}
	}

	if !out.Success {
		return nil, &RequestError{
			Message:    out.Message,
			StatusCode: resp.StatusCode,
		}
	}

	return &out, nil
}
