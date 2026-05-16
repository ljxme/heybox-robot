package heybox

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"

	"heybox-robot/internal/logger"

	"go.uber.org/zap"
)

// CheckAt fetches @-messages from the API.
func (c *Client) CheckAt() ([]AtMessage, error) {
	params := map[string]string{
		"message_type": "16",
		"offset":       "0",
		"limit":        "20",
		"no_more":      "false",
	}

	resp, err := c.Do("GET", "/bbs/app/user/message", nil, params)
	if err != nil {
		return nil, fmt.Errorf("check at: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	var data MessageResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("parse response: %w (body: %s)", err, string(body))
	}

	logger.L.Debug("[HEYBOX] check at response",
		zap.String("stat", data.Stat),
		zap.Int("messages", len(data.Result.Messages)),
	)

	return data.Result.Messages, nil
}

// IsOwner checks if the given user ID matches any configured owner ID.
func IsOwner(uid int, ownerIDs []string) bool {
	uidStr := strconv.Itoa(uid)
	for _, owner := range ownerIDs {
		if owner == uidStr {
			return true
		}
	}
	return false
}
