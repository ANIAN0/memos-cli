package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/ANIAN0/memos-cli/pkg/httpclient"
)

const memosPath = "/api/memos"

type Memo struct {
	Name        string       `json:"name"`
	UID         string       `json:"uid"`
	Parent      string       `json:"parent,omitempty"`
	Content     string       `json:"content"`
	Visibility  string       `json:"visibility"`
	Pinned      bool         `json:"pinned"`
	Tags        []string     `json:"tags"`
	Attachments []Attachment `json:"attachments,omitempty"`
	Creator     string       `json:"creator"`
	CreateTime  string       `json:"createTime"`
	UpdateTime  string       `json:"updateTime"`
}

type MemoClient struct {
	C *httpclient.Client
}

type memoWrite struct {
	Content    string `json:"content,omitempty"`
	Visibility string `json:"visibility,omitempty"`
	Parent     string `json:"parent,omitempty"`
}

// Accept a bare ID or resource name, never an extra path or query.
func resourceID(collection, name string) (string, error) {
	id := strings.TrimPrefix(name, collection+"/")
	if id == "" || id == "." || id == ".." || url.PathEscape(id) != id || strings.ContainsAny(id, "/\\?#") {
		return "", fmt.Errorf("invalid %s ID", collection)
	}
	return id, nil
}

// Tags are derived from Markdown. They cannot be written via updateMask.
func withTags(content string, tags []string) (string, error) {
	if len(tags) == 0 {
		return content, nil
	}
	if content == "" {
		return "", fmt.Errorf("--tags requires --content because tags are part of the memo text")
	}
	labels := make([]string, 0, len(tags))
	for _, raw := range tags {
		tag := strings.TrimPrefix(strings.TrimSpace(raw), "#")
		if tag == "" || strings.ContainsAny(tag, " \t\r\n#") {
			return "", fmt.Errorf("invalid tag %q", raw)
		}
		labels = append(labels, "#"+tag)
	}
	return content + "\n\n" + strings.Join(labels, " "), nil
}

func (m *MemoClient) Create(ctx context.Context, content, visibility string, tags []string) (*Memo, error) {
	text, err := withTags(content, tags)
	if err != nil {
		return nil, err
	}
	return m.create(ctx, memoWrite{Content: text, Visibility: visibility})
}

func (m *MemoClient) create(ctx context.Context, input memoWrite) (*Memo, error) {
	body, err := json.Marshal(input)
	if err != nil {
		return nil, err
	}
	return readMemo(m.C.Post(ctx, memosPath, "application/json", bytes.NewReader(body)))
}

func (m *MemoClient) Get(ctx context.Context, id string) (*Memo, error) {
	uid, err := resourceID("memos", id)
	if err != nil {
		return nil, err
	}
	return readMemo(m.C.Get(ctx, memosPath+"/"+uid))
}

func readMemo(resp *http.Response, err error) (*Memo, error) {
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("memo request failed: HTTP %d", resp.StatusCode)
	}
	var memo Memo
	if err := json.NewDecoder(resp.Body).Decode(&memo); err != nil {
		return nil, fmt.Errorf("decode memo: %w", err)
	}
	if !strings.HasPrefix(memo.Name, "memos/") || memo.Name == "memos/" {
		return nil, fmt.Errorf("memo response has no resource name")
	}
	memo.UID = strings.TrimPrefix(memo.Name, "memos/")
	return &memo, nil
}

func pageParams(size int, token string) url.Values {
	params := url.Values{}
	if size > 0 {
		params.Set("pageSize", strconv.Itoa(size))
	}
	if token != "" {
		params.Set("pageToken", token)
	}
	return params
}

// List keeps comments out of ordinary memo searches.
func (m *MemoClient) List(ctx context.Context, pageSize int, pageToken, filter, sort string) ([]Memo, string, error) {
	where := "parent == null"
	if filter != "" {
		where += " && (" + filter + ")"
	}
	return m.list(ctx, pageSize, pageToken, where, sort)
}

func (m *MemoClient) list(ctx context.Context, pageSize int, pageToken, filter, sort string) ([]Memo, string, error) {
	params := pageParams(pageSize, pageToken)
	params.Set("filter", filter)
	if sort != "" {
		params.Set("orderBy", sort)
	}
	resp, err := m.C.Get(ctx, memosPath+"?"+params.Encode())
	if err != nil {
		return nil, "", fmt.Errorf("list memos: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("list memos failed: HTTP %d", resp.StatusCode)
	}
	var page struct {
		Memos []Memo `json:"memos"`
		Next  string `json:"nextPageToken"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&page); err != nil {
		return nil, "", fmt.Errorf("decode memos: %w", err)
	}
	for i := range page.Memos {
		page.Memos[i].UID = strings.TrimPrefix(page.Memos[i].Name, "memos/")
	}
	return page.Memos, page.Next, nil
}

func (m *MemoClient) Update(ctx context.Context, id, content, visibility string, tags []string) (*Memo, error) {
	uid, err := resourceID("memos", id)
	if err != nil {
		return nil, err
	}
	text, err := withTags(content, tags)
	if err != nil {
		return nil, err
	}
	var mask []string
	if text != "" {
		mask = append(mask, "content")
	}
	if visibility != "" {
		mask = append(mask, "visibility")
	}
	if len(mask) == 0 {
		return nil, fmt.Errorf("memo update requires --content or --visibility")
	}
	body, err := json.Marshal(memoWrite{Content: text, Visibility: visibility})
	if err != nil {
		return nil, err
	}
	path := memosPath + "/" + uid + "?updateMask=" + strings.Join(mask, ",")
	return readMemo(m.C.Patch(ctx, path, "application/json", bytes.NewReader(body)))
}

func (m *MemoClient) Delete(ctx context.Context, id string) error {
	uid, err := resourceID("memos", id)
	if err != nil {
		return err
	}
	return deleted(m.C.Delete(ctx, memosPath+"/"+uid))
}

func deleted(resp *http.Response, err error) error {
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("delete failed: HTTP %d", resp.StatusCode)
	}
	return nil
}

func (m *MemoClient) Search(ctx context.Context, query string, pageSize int, pageToken string) ([]Memo, string, error) {
	return m.List(ctx, pageSize, pageToken, fmt.Sprintf("content.contains(%q)", query), "")
}
