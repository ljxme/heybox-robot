package heybox

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"strconv"

	"heybox-robot/internal/logger"

	"go.uber.org/zap"
)

// GetLinkInfo fetches post content by link_id.
func (c *Client) GetLinkInfo(linkID int) (title string, content []TextDetail, topics, hashtags []TagItem, err error) {
	params := map[string]string{
		"h_src":   "",
		"link_id": strconv.Itoa(linkID),
	}

	resp, err := c.Do("GET", "/bbs/app/link/tree", nil, params)
	if err != nil {
		return "", nil, nil, nil, fmt.Errorf("get link tree: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", nil, nil, nil, fmt.Errorf("read response: %w", err)
	}

	var data LinkTreeResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return "", nil, nil, nil, fmt.Errorf("parse response: %w", err)
	}

	if data.Status == "failed" {
		return "", nil, nil, nil, fmt.Errorf("post unavailable")
	}
	if data.Status != "ok" {
		return "", nil, nil, nil, fmt.Errorf("unexpected status: %s", data.Status)
	}

	title = data.Result.Link.Title
	topics = data.Result.Link.Topics
	hashtags = data.Result.Link.Hashtags

	var contentBlocks []TextDetail
	if err := json.Unmarshal([]byte(data.Result.Link.Text), &contentBlocks); err != nil {
		// The text might be simple string, not JSON array
		contentBlocks = []TextDetail{{Text: data.Result.Link.Text, Type: "text"}}
	}

	return title, contentBlocks, topics, hashtags, nil
}

// CreateComment posts a reply to a comment/thread.
func (c *Client) CreateComment(text, linkID, replyID, rootID string) error {
	form := url.Values{}
	form.Set("is_cy", "")
	form.Set("link_id", linkID)
	form.Set("reply_id", replyID)
	form.Set("root_id", rootID)
	form.Set("text", text)

	resp, err := c.Do("POST", "/bbs/app/comment/create", bytes.NewReader([]byte(form.Encode())), nil)
	if err != nil {
		return fmt.Errorf("create comment: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}

	var result CommentCreateResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("parse response: %w (body: %s)", err, string(body))
	}

	if result.Status != "ok" {
		return fmt.Errorf("comment failed: %s - %s", result.Status, result.Msg)
	}

	logger.L.Info("[HEYBOX] comment created",
		zap.String("link_id", linkID),
		zap.String("reply_id", replyID),
	)
	return nil
}


