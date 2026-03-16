package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	domain "github.com/baiest/discipline/internal/auth/domain"
)

var (
	ErrAuthServiceUnavailable = errors.New("auth service unavailable")
	ErrUnauthorized           = errors.New("unauthorized")
)

// AuthClient communicates with the Auth Service over HTTP.
type AuthClient interface {
	ValidateToken(ctx context.Context, bearerToken string) (*domain.TokenClaims, error)
}

// httpAuthClient is the concrete HTTP implementation.
type httpAuthClient struct {
	baseURL    string
	httpClient *http.Client
}

// NewHTTPAuthClient creates a new HTTP-based AuthClient.
func NewHTTPAuthClient(baseURL string) AuthClient {
	return &httpAuthClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

func (c *httpAuthClient) ValidateToken(ctx context.Context, bearerToken string) (*domain.TokenClaims, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/auth/validate", nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+bearerToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, ErrAuthServiceUnavailable
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		return nil, ErrUnauthorized
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("auth service returned %d", resp.StatusCode)
	}

	var envelope struct {
		Data domain.TokenClaims `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return &envelope.Data, nil
}
