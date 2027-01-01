package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/ANIAN0/memos-cli/pkg/httpclient"
)

const attachmentsPath = "/api/attachments"

type Attachment struct {
	Name         string      `json:"name"`
	UID          string      `json:"uid,omitempty"`
	Filename     string      `json:"filename"`
	Size         json.Number `json:"size"`
	Type         string      `json:"type"`
	CreateTime   string      `json:"createTime"`
	ExternalLink string      `json:"externalLink,omitempty"`
}

type AttachmentClient struct {
	C *httpclient.Client
}

func (a *AttachmentClient) Upload(ctx context.Context, filePath string) (*Attachment, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}
	// The REST gateway takes a JSON attachment. encoding/json encodes []byte as base64.
	body, err := json.Marshal(struct {
		Filename string `json:"filename"`
		Content  []byte `json:"content"`
	}{filepath.Base(filePath), content})
	if err != nil {
		return nil, err
	}
	return readAttachment(a.C.Post(ctx, attachmentsPath, "application/json", bytes.NewReader(body)))
}

func readAttachment(resp *http.Response, err error) (*Attachment, error) {
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("attachment request failed: HTTP %d", resp.StatusCode)
	}
	var att Attachment
	if err := json.NewDecoder(resp.Body).Decode(&att); err != nil {
		return nil, fmt.Errorf("decode attachment: %w", err)
	}
	if !strings.HasPrefix(att.Name, "attachments/") || att.Name == "attachments/" {
		return nil, fmt.Errorf("attachment response has no resource name")
	}
	att.UID = strings.TrimPrefix(att.Name, "attachments/")
	return &att, nil
}

func (a *AttachmentClient) List(ctx context.Context, pageSize int, pageToken string) ([]Attachment, string, error) {
	path := attachmentsPath
	if query := pageParams(pageSize, pageToken).Encode(); query != "" {
		path += "?" + query
	}
	resp, err := a.C.Get(ctx, path)
	if err != nil {
		return nil, "", fmt.Errorf("list attachments: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("list attachments failed: HTTP %d", resp.StatusCode)
	}
	var page struct {
		Attachments []Attachment `json:"attachments"`
		Next        string       `json:"nextPageToken"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&page); err != nil {
		return nil, "", fmt.Errorf("decode attachments: %w", err)
	}
	for i := range page.Attachments {
		page.Attachments[i].UID = strings.TrimPrefix(page.Attachments[i].Name, "attachments/")
	}
	return page.Attachments, page.Next, nil
}

// Get reads metadata first. The API resource itself does not contain the file.
func (a *AttachmentClient) Get(ctx context.Context, id, outputPath string) error {
	uid, err := resourceID("attachments", id)
	if err != nil {
		return err
	}
	att, err := readAttachment(a.C.Get(ctx, attachmentsPath+"/"+uid))
	if err != nil {
		return err
	}
	if att.ExternalLink != "" {
		return fmt.Errorf("external attachment: download from its original location")
	}
	size, err := att.Size.Int64()
	if err != nil || size < 0 || att.UID != uid || !filepath.IsLocal(att.Filename) || strings.ContainsAny(att.Filename, "/\\") || att.Filename == "." {
		return fmt.Errorf("invalid attachment metadata")
	}
	useOriginalName := outputPath == ""
	if useOriginalName {
		outputPath = att.Filename
	}

	resp, err := a.C.Get(ctx, "/file/attachments/"+uid+"/"+url.PathEscape(att.Filename))
	if err != nil {
		return fmt.Errorf("download attachment: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download failed: HTTP %d", resp.StatusCode)
	}
	if strings.HasPrefix(resp.Header.Get("Content-Type"), "text/html") &&
		!strings.HasPrefix(resp.Header.Get("Content-Disposition"), "attachment") {
		return fmt.Errorf("download returned an HTML page")
	}
	dir := filepath.Dir(outputPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	// Never replace an existing file with a truncated response.
	f, err := os.CreateTemp(dir, ".memos-download-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	n, copyErr := io.Copy(f, resp.Body)
	closeErr := f.Close()
	if copyErr != nil {
		return copyErr
	}
	if closeErr != nil {
		return closeErr
	}
	if n != size {
		return fmt.Errorf("attachment size mismatch: expected %d bytes, received %d", size, n)
	}
	if useOriginalName {
		// A server-supplied name must never overwrite a local file.
		return os.Link(f.Name(), outputPath)
	}
	return os.Rename(f.Name(), outputPath)
}

func (a *AttachmentClient) Delete(ctx context.Context, id string) error {
	uid, err := resourceID("attachments", id)
	if err != nil {
		return err
	}
	return deleted(a.C.Delete(ctx, attachmentsPath+"/"+uid))
}
