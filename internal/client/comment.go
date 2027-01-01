package client

import (
	"context"
	"fmt"

	"github.com/ANIAN0/memos-cli/pkg/httpclient"
)

// Evework stores a comment as a memo whose parent is another memo.
type Comment = Memo

type CommentClient struct {
	C *httpclient.Client
}

func (c *CommentClient) List(ctx context.Context, memoID string, pageSize int, pageToken string) ([]Comment, string, error) {
	uid, err := resourceID("memos", memoID)
	if err != nil {
		return nil, "", err
	}
	memos := MemoClient{C: c.C}
	return memos.list(ctx, pageSize, pageToken, fmt.Sprintf("parent == %q", "memos/"+uid), "")
}

func (c *CommentClient) Create(ctx context.Context, memoID, content string) (*Comment, error) {
	return c.CreateWithVisibility(ctx, memoID, content, "PRIVATE")
}

func (c *CommentClient) CreateWithVisibility(ctx context.Context, memoID, content, visibility string) (*Comment, error) {
	switch visibility {
	case "PRIVATE", "PROTECTED", "PUBLIC":
	default:
		return nil, fmt.Errorf("invalid comment visibility: expected PRIVATE, PROTECTED or PUBLIC")
	}
	uid, err := resourceID("memos", memoID)
	if err != nil {
		return nil, err
	}
	memos := MemoClient{C: c.C}
	return memos.create(ctx, memoWrite{Parent: "memos/" + uid, Content: content, Visibility: visibility})
}
