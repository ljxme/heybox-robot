package database

import (
	"database/sql"
	"fmt"
	"time"

	"heybox-robot/internal/models"

	_ "github.com/mattn/go-sqlite3"
)

type SQLiteDB struct {
	db *sql.DB
}

func NewSQLite(path string) (*SQLiteDB, error) {
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	s := &SQLiteDB{db: db}
	if err := s.Init(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *SQLiteDB) Init() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS at_messages (
			msg_id INTEGER PRIMARY KEY,
			comment_a_id INTEGER NOT NULL,
			comment_root_id INTEGER DEFAULT 0,
			link_id INTEGER NOT NULL,
			user_a_id INTEGER NOT NULL,
			comment_text TEXT DEFAULT '',
			replied INTEGER DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS posts (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			post_id INTEGER NOT NULL,
			title TEXT DEFAULT '',
			content TEXT DEFAULT '',
			content_hash TEXT NOT NULL,
			created_at INTEGER NOT NULL,
			UNIQUE(content_hash)
		)`,
	}
	for _, q := range queries {
		if _, err := s.db.Exec(q); err != nil {
			return fmt.Errorf("exec schema: %w", err)
		}
	}
	return nil
}

func (s *SQLiteDB) Close() error {
	return s.db.Close()
}

func (s *SQLiteDB) InsertMessage(msgID, commentID, rootID, linkID, userID int, text string, replied bool) error {
	r := 0
	if replied {
		r = 1
	}
	_, err := s.db.Exec(
		`INSERT INTO at_messages (msg_id, comment_a_id, comment_root_id, link_id, user_a_id, comment_text, replied)
		 VALUES (?,?,?,?,?,?,?) ON CONFLICT(msg_id) DO NOTHING`,
		msgID, commentID, rootID, linkID, userID, text, r,
	)
	return err
}

func (s *SQLiteDB) MarkReplied(commentID int) error {
	_, err := s.db.Exec(`UPDATE at_messages SET replied=1 WHERE comment_a_id=?`, commentID)
	return err
}

func (s *SQLiteDB) GetPendingReplies(limit int) ([]models.PendingReply, error) {
	rows, err := s.db.Query(
		`SELECT msg_id, comment_a_id, comment_root_id, link_id, user_a_id, comment_text
		 FROM at_messages WHERE replied=0 LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []models.PendingReply
	for rows.Next() {
		var pr models.PendingReply
		if err := rows.Scan(&pr.MsgID, &pr.CommentID, &pr.RootID, &pr.LinkID, &pr.UserID, &pr.Text); err != nil {
			return nil, err
		}
		result = append(result, pr)
	}
	return result, rows.Err()
}

func (s *SQLiteDB) HasMessages() (bool, error) {
	var count int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM at_messages`).Scan(&count)
	return count > 0, err
}

func (s *SQLiteDB) InsertPost(postID int64, title, content, contentHash string, createdAt int64) error {
	_, err := s.db.Exec(
		`INSERT INTO posts (post_id, title, content, content_hash, created_at)
		 VALUES (?,?,?,?,?) ON CONFLICT(content_hash) DO NOTHING`,
		postID, title, content, contentHash, createdAt,
	)
	return err
}

func (s *SQLiteDB) IsDuplicateContent(contentHash string) (bool, error) {
	var count int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM posts WHERE content_hash=?`, contentHash).Scan(&count)
	return count > 0, err
}

func (s *SQLiteDB) GetTodayPostCount() (int, error) {
	today := time.Now().Format("2006-01-02")
	startOfDay := time.Date(time.Now().Year(), time.Now().Month(), time.Now().Day(), 0, 0, 0, 0, time.Local).Unix()
	return s.countSince("posts", startOfDay, today)
}

func (s *SQLiteDB) GetTodayReplyCount() (int, error) {
	today := time.Now().Format("2006-01-02")
	startOfDay := time.Date(time.Now().Year(), time.Now().Month(), time.Now().Day(), 0, 0, 0, 0, time.Local).Unix()
	return s.countSince("at_messages", startOfDay, today)
}

func (s *SQLiteDB) countSince(table string, sinceUnix int64, _ string) (int, error) {
	var count int
	query := fmt.Sprintf(`SELECT COUNT(*) FROM %s WHERE replied=1`, table)
	err := s.db.QueryRow(query).Scan(&count)
	return count, err
}
