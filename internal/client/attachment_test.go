package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/ANIAN0/memos-cli/pkg/httpclient"
)

func setupMockAttachments(handler http.HandlerFunc) (*httptest.Server, *httpclient.Client) {
	srv := httptest.NewServer(handler)
	c := httpclient.New(srv.URL)
	return srv, c
}

func TestAttachmentClient_Upload_Success(t *testing.T) {
	srv, c := setupMockAttachments(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/attachments" && r.Method == "POST" {
			var body struct {
				Filename string `json:"filename"`
				Content  []byte `json:"content"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Filename != "test.txt" || string(body.Content) != "hello world" || r.Header.Get("Content-Type") != "application/json" {
				t.Errorf("unexpected upload: %+v (%v)", body, err)
			}
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"name":"attachments/123","filename":"test.txt","size":"11","type":"text/plain"}`))
			return
		}
		w.WriteHeader(404)
	})
	defer srv.Close()

	// Create temp file
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")
	os.WriteFile(testFile, []byte("hello world"), 0644)

	ac := &AttachmentClient{C: c}
	att, err := ac.Upload(context.Background(), testFile)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if att.Name != "attachments/123" {
		t.Errorf("name = %q, want %q", att.Name, "attachments/123")
	}
}

func TestAttachmentClient_List_Success(t *testing.T) {
	srv, c := setupMockAttachments(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/attachments" && r.Method == "GET" {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"attachments":[{"name":"attachments/1","filename":"a.txt","size":"100"},{"name":"attachments/2","filename":"b.png","size":200}],"nextPageToken":"next"}`))
			return
		}
		w.WriteHeader(404)
	})
	defer srv.Close()

	ac := &AttachmentClient{C: c}
	atts, next, err := ac.List(context.Background(), 0, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(atts) != 2 || next != "next" || atts[0].Size.String() != "100" {
		t.Errorf("expected 2 attachments, got %d", len(atts))
	}
}

func TestAttachmentClient_List_WithPageSize(t *testing.T) {
	var size, token string
	srv, c := setupMockAttachments(func(w http.ResponseWriter, r *http.Request) {
		size, token = r.URL.Query().Get("pageSize"), r.URL.Query().Get("pageToken")
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"attachments":[]}`))
	})
	defer srv.Close()

	ac := &AttachmentClient{C: c}
	_, _, err := ac.List(context.Background(), 10, "next")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if size != "10" || token != "next" {
		t.Errorf("pageSize=%s, pageToken=%s", size, token)
	}
}

func TestAttachmentClient_Get_Success(t *testing.T) {
	fileContent := []byte("attachment content")
	srv, c := setupMockAttachments(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/attachments/123" && r.Method == "GET" {
			w.Write([]byte(`{"name":"attachments/123","filename":"test #1.txt","size":"18"}`))
			return
		}
		if r.URL.EscapedPath() == "/file/attachments/123/test%20%231.txt" && r.Method == "GET" {
			w.Write(fileContent)
			return
		}
		w.WriteHeader(404)
	})
	defer srv.Close()

	tmpDir := t.TempDir()
	outputFile := filepath.Join(tmpDir, "downloaded.txt")

	ac := &AttachmentClient{C: c}
	err := ac.Get(context.Background(), "123", outputFile)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	savedContent, _ := os.ReadFile(outputFile)
	if string(savedContent) != string(fileContent) {
		t.Errorf("content mismatch: got %q, want %q", string(savedContent), string(fileContent))
	}
}

func TestAttachmentClient_Delete_Success(t *testing.T) {
	srv, c := setupMockAttachments(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/attachments/123" && r.Method == "DELETE" {
			w.WriteHeader(200)
			return
		}
		w.WriteHeader(404)
	})
	defer srv.Close()

	ac := &AttachmentClient{C: c}
	err := ac.Delete(context.Background(), "123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestAttachmentClient_Delete_WithPrefix(t *testing.T) {
	srv, c := setupMockAttachments(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/attachments/456" && r.Method == "DELETE" {
			w.WriteHeader(200)
			return
		}
		w.WriteHeader(404)
	})
	defer srv.Close()

	ac := &AttachmentClient{C: c}
	err := ac.Delete(context.Background(), "attachments/456")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
