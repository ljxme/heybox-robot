package bot

import (
	"context"
	"strconv"

	"heybox-robot/internal/ai"
	"heybox-robot/internal/logger"
	"heybox-robot/internal/models"

	"go.uber.org/zap"
)

// PendingReply is an alias for models.PendingReply for convenience.
type PendingReply = models.PendingReply

// replyToMessage handles a single @-message reply.
func (o *Orchestrator) replyToMessage(ctx context.Context, pr PendingReply) {
	if pr.CommentID == 0 {
		return
	}

	// Get the post content from xiaoheihe
	title, content, topics, hashtags, err := o.client.GetLinkInfo(pr.LinkID)
	if err != nil {
		logger.L.Error("[BOT] get link info failed",
			zap.Int("link_id", pr.LinkID),
			zap.Error(err),
		)
		o.markError()
		return
	}

	// Build AI messages using the ai prompt builder
	msgs := ai.BuildReplyMessages(&o.cfg.AI, title, content, topics, hashtags, pr.Text)
	replyText, _, err := o.ai.Chat(msgs)
	if err != nil || replyText == "" {
		logger.L.Error("[BOT] AI reply failed", zap.Error(err))
		o.markError()
		return
	}

	// Post the reply via xiaoheihe API
	if err := o.client.CreateComment(
		replyText,
		strconv.Itoa(pr.LinkID),
		strconv.Itoa(pr.CommentID),
		strconv.Itoa(pr.RootID),
	); err != nil {
		logger.L.Error("[BOT] create comment failed",
			zap.Int("link_id", pr.LinkID),
			zap.Error(err),
		)
		o.markError()
		return
	}

	// Mark as replied in database
	if err := o.db.MarkReplied(pr.CommentID); err != nil {
		logger.L.Error("[BOT] mark replied failed", zap.Error(err))
	}

	logger.L.Info("[BOT] reply completed",
		zap.Int("comment_id", pr.CommentID),
		zap.Int("link_id", pr.LinkID),
	)
}

// markError increments the error counter for connection health.
func (o *Orchestrator) markError() {
	logger.L.Warn("[BOT] operation failed, will retry on next cycle")
}
