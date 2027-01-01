package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ANIAN0/memos-cli/pkg/httpclient"
)

func setupMockComments(handler http.HandlerFunc) (*httptest.Server, *httpclient.Client) {
	srv := httptest.NewServer(handler)
	c := httpclient.New(srv.URL)
	return srv, c
}

func TestCommentClient_List_Success(t *testing.T) {
	srv, c := setupMockComments(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/memos" && r.Method == "GET" && r.URL.Query().Get("filter") == `parent == "memos/123"` {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"memos":[{"name":"memos/1","content":"great!"},{"name":"memos/2","content":"thanks"}]}`))
			return
		}
		w.WriteHeader(404)
	})
	defer srv.Close()

	cc := &CommentClient{C: c}
	comments, _, err := cc.List(context.Background(), "123", 0, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(comments) != 2 {
		t.Errorf("expected 2 comments, got %d", len(comments))
	}
	if comments[0].Content != "great!" {
		t.Errorf("comments[0].Content = %q, want %q", comments[0].Content, "great!")
	}
}

func TestCommentClient_List_WithPrefix(t *testing.T) {
	srv, c := setupMockComments(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/memos" && r.Method == "GET" && r.URL.Query().Get("filter") == `parent == "memos/456"` {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"memos":[]}`))
			return
		}
		w.WriteHeader(404)
	})
	defer srv.Close()

	cc := &CommentClient{C: c}
	comments, _, err := cc.List(context.Background(), "memos/456", 0, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(comments) != 0 {
		t.Errorf("expected 0 comments, got %d", len(comments))
	}
}

func TestCommentClient_List_404(t *testing.T) {
	srv, c := setupMockComments(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(404)
	})
	defer srv.Close()

	cc := &CommentClient{C: c}
	_, _, err := cc.List(context.Background(), "nonexistent", 0, "")
	if err == nil {
		t.Error("expected error on 404")
	}
}

func TestCommentClient_Create_Success(t *testing.T) {
	srv, c := setupMockComments(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/memos" && r.Method == "POST" {
			var request memoWrite
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil || request.Parent != "memos/123" || request.Visibility != "PRIVATE" || request.Content != "nice work!" {
				t.Errorf("unexpected comment: %+v (%v)", request, err)
			}
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"name":"memos/3","parent":"memos/123","content":"nice work!"}`))
			return
		}
		w.WriteHeader(404)
	})
	defer srv.Close()

	cc := &CommentClient{C: c}
	comment, err := cc.Create(context.Background(), "123", "nice work!")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if comment.Parent != "memos/123" || comment.Content != "nice work!" {
		t.Errorf("comment.Content = %q, want %q", comment.Content, "nice work!")
	}
}

func TestCommentClient_Create_Protected(t *testing.T) {
	srv, c := setupMockComments(func(w http.ResponseWriter, r *http.Request) {
		var request memoWrite
		if r.Method != "POST" || r.URL.Path != "/api/memos" || json.NewDecoder(r.Body).Decode(&request) != nil ||
			request.Parent != "memos/123" || request.Visibility != "PROTECTED" || request.Content != "answer" {
			t.Errorf("unexpected comment: %+v", request)
		}
		json.NewEncoder(w).Encode(Memo{Name: "memos/456", Parent: request.Parent, Visibility: request.Visibility})
	})
	defer srv.Close()
	cc := CommentClient{C: c}
	comment, err := cc.CreateWithVisibility(context.Background(), "memos/123", "answer", "PROTECTED")
	if err != nil || comment.Visibility != "PROTECTED" {
		t.Fatalf("expected a protected comment, got %+v, %v", comment, err)
	}
}

func TestCommentClient_Create_EmptyParent(t *testing.T) {
	cc := CommentClient{}
	if _, err := cc.Create(context.Background(), "", "test"); err == nil {
		t.Error("an empty parent must not create a top-level memo")
	}
}
