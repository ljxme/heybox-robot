package bot

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"heybox-robot/internal/logger"

	"go.uber.org/zap"
)

// runAutoComment is the automatic comment goroutine. It:
// 1. Fetches hot posts from the feed
// 2. Uses AI to generate relevant replies based on post content
// 3. Replies to those posts in the comment section
// This is the "水帖" (watering/comment farming) behavior.
func (o *Orchestrator) runAutoComment(ctx context.Context) {
	defer o.wg.Done()

	// Brief delay so @-reply system initializes first
	select {
	case <-time.After(10 * time.Second):
	case <-ctx.Done():
		return
	}

	logger.L.Info("[AUTO] auto-comment engine started")

	for {
		// Check daily reply quota
		replyCount, err := o.db.GetTodayReplyCount()
		if err != nil {
			logger.L.Error("[AUTO] get daily reply count failed", zap.Error(err))
		}

		if replyCount < o.cfg.AutoComment.MaxDailyReplies {
			o.replyToHotPosts(ctx)
		} else {
			logger.L.Info("[AUTO] daily reply limit reached",
				zap.Int("replied", replyCount),
				zap.Int("max", o.cfg.AutoComment.MaxDailyReplies),
			)
		}

		// Random interval before next cycle
		interval := o.randomCommentInterval()
		logger.L.Debug("[AUTO] next cycle in", zap.Duration("interval", interval))

		select {
		case <-time.After(interval):
		case <-ctx.Done():
			return
		}
	}
}

// replyToHotPosts fetches hot posts and replies to them with AI-generated comments.
func (o *Orchestrator) replyToHotPosts(ctx context.Context) {
	hotPosts, err := o.client.GetHotPosts(5)
	if err != nil {
		logger.L.Error("[AUTO] get hot posts failed", zap.Error(err))
		return
	}

	if len(hotPosts) == 0 {
		logger.L.Debug("[AUTO] no hot posts to reply to")
		return
	}

	logger.L.Info("[AUTO] replying to hot posts", zap.Int("count", len(hotPosts)))

	for _, post := range hotPosts {
		if ctx.Err() != nil {
			return
		}
		if post.LinkID == 0 {
			continue
		}

		// Build a prompt based on the post content
		prompt := fmt.Sprintf(
			"以下是小黑盒上的一个帖子：\n标题：%s\n内容：%s\n\n请以自然的口吻发表一个简短有趣的评论（20-80字）。评论要贴合帖子内容，不要提及你是AI，不要回复太假大空。",
			post.Title, post.Description,
		)

		replyText, err := o.ai.ChatSimple(
			"你是一个活跃的小黑盒游戏社区用户。你的评论要自然、口语化、有真情实感。",
			prompt,
		)
		if err != nil || replyText == "" {
			logger.L.Warn("[AUTO] AI generate comment failed", zap.Error(err))
			continue
		}

		// Post the comment
		linkID := fmt.Sprintf("%d", post.LinkID)
		if err := o.client.CreateComment(replyText, linkID, "0", "0"); err != nil {
			logger.L.Warn("[AUTO] reply to post failed",
				zap.Int("link_id", post.LinkID),
				zap.Error(err),
			)
			continue
		}

		logger.L.Info("[AUTO] replied to post",
			zap.Int("link_id", post.LinkID),
			zap.String("title", post.Title),
		)

		// Rate limit between replies — random delay 30-90s
		delay := 30 + rand.Intn(60)
		select {
		case <-time.After(time.Duration(delay) * time.Second):
		case <-ctx.Done():
			return
		}
	}
}

// randomCommentInterval returns a random interval between min and max.
func (o *Orchestrator) randomCommentInterval() time.Duration {
	min := o.cfg.AutoComment.IntervalMinSec
	max := o.cfg.AutoComment.IntervalMaxSec
	if max <= min {
		max = min + 300
	}
	sec := min + rand.Intn(max-min)
	return time.Duration(sec) * time.Second
}
