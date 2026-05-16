package models

// PendingReply represents an @-mention that needs a reply.
type PendingReply struct {
	MsgID     int
	CommentID int
	RootID    int
	LinkID    int
	UserID    int
	Text      string
}

// DailyStats tracks daily comment/reply counts.
type DailyStats struct {
	Date        string // "2006-01-02"
	CommentCount int
}
