// Package client provides Memos API clients.
package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/ANIAN0/memos-cli/pkg/httpclient"
)

// AuthClient handles authentication operations.
type AuthClient struct {
	C *httpclient.Client
}

// User represents a Memos user.
type User struct {
	Name        string `json:"name"` // "users/123"
	UID         string `json:"uid"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	Email       string `json:"email"`
	Role        string `json:"role"` // ADMIN, USER
	Avatar      string `json:"avatar"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

// GetCurrentUserName identifies the authenticated account even when it has no memos.
func (a *AuthClient) GetCurrentUserName(ctx context.Context) (string, error) {
	resp, err := a.C.Get(ctx, "/api/auth/me")
	if err != nil {
		return "", fmt.Errorf("get current user: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("get current user failed: HTTP %d", resp.StatusCode)
	}

	var result struct {
		User User `json:"user"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode current user: %w", err)
	}
	if result.User.Username == "" {
		return "", fmt.Errorf("current user response has no username")
	}
	return result.User.Username, nil
}
