package heybox

import (
	"encoding/json"
	"io"
	"strconv"
)

// GetHotPosts fetches hot posts from the feed — used for auto-commenting.
func (c *Client) GetHotPosts(limit int) ([]FeedLink, error) {
	params := map[string]string{
		"limit":     strconv.Itoa(limit),
		"recommend": "1",
		"is_master": "0",
		"is_hot":    "1",
	}
	resp, err := c.Do("GET", "/bbs/app/feed/link", nil, params)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var data FeedResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, err
	}
	return data.Result.Links, nil
}

// GetFeed fetches the general feed (non-hot). If beforeID is 0, fetches the first page.
func (c *Client) GetFeed(beforeID int) ([]FeedLink, error) {
	params := map[string]string{
		"limit":     "20",
		"recommend": "1",
		"is_master": "0",
	}
	if beforeID > 0 {
		params["before_id"] = strconv.Itoa(beforeID)
	}

	resp, err := c.Do("GET", "/bbs/app/feed/link", nil, params)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var data FeedResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, err
	}
	return data.Result.Links, nil
}
