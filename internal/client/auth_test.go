package client

import (
	"context"
	"net/http"
	"testing"
)

func TestCurrentUser(t *testing.T) {
	srv, c := setupMockMemos(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/auth/me" || r.Method != "GET" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		w.Write([]byte(`{"user":{"name":"users/42","username":"alice"}}`))
	})
	defer srv.Close()
	ac := AuthClient{C: c}
	got, err := ac.GetCurrentUserName(context.Background())
	if err != nil || got != "alice" {
		t.Fatalf("username=%q, err=%v", got, err)
	}
}

func TestCurrentUserRequiresIdentity(t *testing.T) {
	srv, c := setupMockMemos(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{}`))
	})
	defer srv.Close()
	ac := AuthClient{C: c}
	if _, err := ac.GetCurrentUserName(context.Background()); err == nil {
		t.Error("empty user should not count as a successful login")
	}
}
