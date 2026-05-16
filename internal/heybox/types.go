package heybox

// --- API Response Types ---

// QRCodeResponse is the response from /account/get_qrcode_url/
type QRCodeResponse struct {
	Status string `json:"status"`
	Msg    string `json:"msg"`
	Result struct {
		QRUrl    string `json:"qr_url"`
		Expire   int    `json:"expire"`
		ErrMsg   string `json:"error_msg"`
		Err      string `json:"error"`
		NickName string `json:"nickname"`
	} `json:"result"`
}

// QRStateResponse is the response from /account/qr_state/
type QRStateResponse struct {
	Status string `json:"status"`
	Msg    string `json:"msg"`
	Result struct {
		Err      string `json:"error"`
		ErrMsg   string `json:"error_msg"`
		NickName string `json:"nickname"`
	} `json:"result"`
}

// MessageResponse is the response from /bbs/app/user/message
type MessageResponse struct {
	Msg    string `json:"msg"`
	Result struct {
		Messages []AtMessage `json:"messages"`
	} `json:"result"`
	Stat    string `json:"stat"`
	Version string `json:"version"`
}

// AtMessage represents an @-mention message.
type AtMessage struct {
	CommentID     int    `json:"comment_a_id"`
	CommentText   string `json:"comment_a_text"`
	MsgID         int    `json:"message_id"`
	RootCommentID int    `json:"root_comment_id"`
	LinkID        int    `json:"linkid"`
	UserID        int    `json:"userid_a"`
}

// LinkTreeResponse is the response from /bbs/app/link/tree
type LinkTreeResponse struct {
	Msg    string `json:"msg"`
	Result struct {
		Link LinkInfo `json:"link"`
	} `json:"result"`
	Status string `json:"status"`
}

// LinkInfo contains details about a post/thread.
type LinkInfo struct {
	Title     string      `json:"title"`
	Text      string      `json:"text"`
	Topics    []TagItem   `json:"topics"`
	Hashtags  []TagItem   `json:"hashtags"`
}

// TagItem represents a topic or hashtag.
type TagItem struct {
	Name string `json:"name"`
}

// TextDetail is a content block within a post (text/html/image).
type TextDetail struct {
	Text string `json:"text"`
	Type string `json:"type"`
	URL  string `json:"url"`
}

// CommentCreateResponse is the response from /bbs/app/comment/create
type CommentCreateResponse struct {
	Status string `json:"status"`
	Msg    string `json:"msg"`
}

// FeedResponse is the response from /bbs/app/feed/link
type FeedResponse struct {
	Status string `json:"status"`
	Result struct {
		Links []FeedLink `json:"links"`
	} `json:"result"`
}

// FeedLink represents a post in the feed.
type FeedLink struct {
	LinkID      int    `json:"link_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Content     string `json:"content"`
	UserID      int    `json:"userid"`
}

// --- Auth Types ---

// AuthData holds authentication state.
type AuthData struct {
	Cookie   string `json:"cookie"`
	HeyboxID string `json:"heybox_id"`
	Time     int    `json:"time"` // login timestamp
}

// CookieFile is the on-disk format for auth persistence.
type CookieFile struct {
	Cookie   string `json:"cookie"`
	HeyBoxID string `json:"heyboxId"`
	Time     int    `json:"time"`
}
