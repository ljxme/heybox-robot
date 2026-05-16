package ai

import (
	"fmt"
	"strings"

	"heybox-robot/internal/config"
	"heybox-robot/internal/heybox"
)

// BuildReplyMessages constructs the messages array for an @-message reply.
func BuildReplyMessages(cfg *config.AIConfig, linkTitle string, contentBlocks []heybox.TextDetail, topics, hashtags []heybox.TagItem, userText string) []any {
	// Build system prompt with topic/tag injection
	prompt := cfg.ReplyPrompt
	var topStr, tagStr strings.Builder
	for _, t := range topics {
		if topStr.Len() > 0 {
			topStr.WriteString(", ")
		}
		topStr.WriteString(t.Name)
	}
	for _, h := range hashtags {
		if tagStr.Len() > 0 {
			tagStr.WriteString(", ")
		}
		tagStr.WriteString(h.Name)
	}
	prompt = strings.ReplaceAll(prompt, "?!top!?", topStr.String())
	prompt = strings.ReplaceAll(prompt, "?!tag!?", tagStr.String())

	// Build post content
	var postContent strings.Builder
	postContent.WriteString("以下是帖子内容：\n标题：" + linkTitle + "\n")
	for _, block := range contentBlocks {
		if block.Type == "text" || block.Type == "html" {
			postContent.WriteString(block.Text)
			postContent.WriteString("\n")
		}
	}
	postContent.WriteString("\n以上是帖子内容。" + userText)

	sys := ChatMessageString{Role: "system", Content: prompt}
	user := ChatMessageString{Role: "user", Content: postContent.String()}

	return []any{sys, user}
}

// BuildPostPrompt constructs the messages array for generating a new water-post.
func BuildPostPrompt(cfg *config.AIConfig) []any {
	prompt := cfg.PostPrompt
	if prompt == "" {
		prompt = "你是一个活跃的小黑盒游戏社区用户，请生成一个有趣的游戏讨论帖子。要求：1. 标题要吸引人 2. 内容50-200字 3. 不要提及你是AI 4. 格式：第一行是标题，空一行后是内容。"
	}

	sys := ChatMessageString{Role: "system", Content: "你是一个活跃的小黑盒游戏社区用户。"}
	user := ChatMessageString{Role: "user", Content: prompt}

	return []any{sys, user}
}

// ParsePostContent parses AI-generated text into title and body.
// Expected format: first line = title, rest = body.
func ParsePostContent(text string) (title, body string, err error) {
	lines := strings.SplitN(strings.TrimSpace(text), "\n", 2)
	if len(lines) == 0 || strings.TrimSpace(lines[0]) == "" {
		return "", "", fmt.Errorf("no title in generated content")
	}
	title = strings.TrimSpace(lines[0])
	if len(lines) > 1 {
		body = strings.TrimSpace(lines[1])
	} else {
		body = title // fallback
	}
	return title, body, nil
}
