package database

import "heybox-robot/internal/models"

// Database defines the storage interface.
type Database interface {
	// Init creates tables and prepares the database.
	Init() error

	// Close cleanly shuts down the database.
	Close() error

	// --- @-message tracking ---

	InsertMessage(msgID, commentID, rootID, linkID, userID int, text string, replied bool) error
	MarkReplied(commentID int) error
	GetPendingReplies(limit int) ([]models.PendingReply, error)
	HasMessages() (bool, error)

	// --- Post tracking ---

	InsertPost(postID int64, title, content, contentHash string, createdAt int64) error
	IsDuplicateContent(contentHash string) (bool, error)
	GetTodayPostCount() (int, error)
	GetTodayReplyCount() (int, error)
}
