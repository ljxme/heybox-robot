package ai

// ContentBlock represents a piece of content (text or image) for vision models.
type ContentBlock struct {
	Type   string `json:"type"`            // "text" or "image_url"
	Text   string `json:"text,omitempty"`
	ImgURL *struct {
		URL string `json:"url"`
	} `json:"image_url,omitempty"`
}

// ChatMessage represents a message in the chat completion request.
type ChatMessage struct {
	Role    string        `json:"role"`
	Content []ContentBlock `json:"content"`
}

// ChatMessageString is a variant where content is a plain string (for system messages).
type ChatMessageString struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// CompletionRequest is the request body for OpenAI-compatible chat completions.
type CompletionRequest struct {
	Model    string `json:"model"`
	Messages []any  `json:"messages"`
	Stream   bool   `json:"stream"`
}

// CompletionChoice represents one choice in the response.
type CompletionChoice struct {
	Index int `json:"index"`
	Msg   struct {
		Role    string `json:"role"`
		Content string `json:"content"`
		Reason  string `json:"reasoning_content,omitempty"`
	} `json:"message"`
}

// CompletionResponse is the response from the AI API.
type CompletionResponse struct {
	Choices []CompletionChoice `json:"choices"`
	Usage   struct {
		TotalToken int `json:"total_tokens"`
	} `json:"usage"`
}
