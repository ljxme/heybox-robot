package bot

import (
	"context"
	"sync"
	"time"

	"heybox-robot/internal/config"
	"heybox-robot/internal/database"
	"heybox-robot/internal/heybox"
	"heybox-robot/internal/logger"

	"go.uber.org/zap"
)

// Orchestrator manages the bot's goroutines and lifecycle.
type Orchestrator struct {
	cfg    *config.Config
	client *heybox.Client
	ai     AIClient
	db     database.Database

	wg      sync.WaitGroup
	stopCh  chan struct{}
	stopped bool
	mu      sync.Mutex
}

// AIClient is the interface the orchestrator needs from the AI module.
type AIClient interface {
	Chat(messages []any) (string, int, error)
	ChatSimple(systemPrompt, userPrompt string) (string, error)
}

// NewOrchestrator creates a new bot orchestrator.
func NewOrchestrator(cfg *config.Config, client *heybox.Client, ai AIClient, db database.Database) *Orchestrator {
	return &Orchestrator{
		cfg:    cfg,
		client: client,
		ai:     ai,
		db:     db,
		stopCh: make(chan struct{}),
	}
}

// Start launches all bot goroutines. Blocks until ctx is cancelled.
func (o *Orchestrator) Start(ctx context.Context) error {
	if !o.client.IsAuthenticated() {
		logger.L.Warn("[BOT] not authenticated — only login-mode commands will work")
	}

	logger.L.Info("[BOT] starting orchestrator")

	o.mu.Lock()
	o.stopped = false
	o.mu.Unlock()

	// Start @-message checker
	o.wg.Add(1)
	go o.runCheckAt(ctx)

	// Start auto-reply worker
	o.wg.Add(1)
	go o.runAutoReply(ctx)

	// Start auto-comment (水帖回帖) if enabled
	if o.cfg.AutoComment.Enabled {
		o.wg.Add(1)
		go o.runAutoComment(ctx)
		logger.L.Info("[BOT] auto-comment enabled",
			zap.Int("interval_min", o.cfg.AutoComment.IntervalMinSec),
			zap.Int("interval_max", o.cfg.AutoComment.IntervalMaxSec),
			zap.Int("max_daily", o.cfg.AutoComment.MaxDailyReplies),
		)
	}

	// Wait for shutdown
	<-ctx.Done()
	logger.L.Info("[BOT] shutdown signal received")

	o.mu.Lock()
	o.stopped = true
	close(o.stopCh)
	o.mu.Unlock()

	o.wg.Wait()
	logger.L.Info("[BOT] all goroutines exited")
	return nil
}

// runCheckAt periodically checks for @-messages.
func (o *Orchestrator) runCheckAt(ctx context.Context) {
	defer o.wg.Done()

	interval := time.Duration(o.cfg.Reply.CheckInterval) * time.Second
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// Do an initial check
	o.checkAndStore(ctx)

	for {
		select {
		case <-ticker.C:
			o.checkAndStore(ctx)
		case <-ctx.Done():
			return
		}
	}
}

func (o *Orchestrator) checkAndStore(ctx context.Context) {
	messages, err := o.client.CheckAt()
	if err != nil {
		logger.L.Error("[BOT] check @ failed", zap.Error(err))
		return
	}

	for _, msg := range messages {
		if !heybox.IsOwner(msg.UserID, o.cfg.Reply.OwnerIDs) {
			continue
		}
		if err := o.db.InsertMessage(
			msg.MsgID, msg.CommentID, msg.RootCommentID,
			msg.LinkID, msg.UserID, msg.CommentText, false,
		); err != nil {
			logger.L.Error("[BOT] store message failed", zap.Error(err), zap.Int("msg_id", msg.MsgID))
		}
	}

	logger.L.Debug("[BOT] check @ completed",
		zap.Int("found", len(messages)),
	)
}

// runAutoReply continuously processes pending @-replies.
func (o *Orchestrator) runAutoReply(ctx context.Context) {
	defer o.wg.Done()

	interval := time.Duration(o.cfg.Reply.ReplyInterval) * time.Second
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		// Process pending replies
		o.processPendingReplies(ctx)

		select {
		case <-ticker.C:
		case <-ctx.Done():
			return
		}
	}
}

func (o *Orchestrator) processPendingReplies(ctx context.Context) {
	pending, err := o.db.GetPendingReplies(3)
	if err != nil {
		logger.L.Error("[BOT] get pending replies failed", zap.Error(err))
		return
	}
	if len(pending) == 0 {
		return
	}

	logger.L.Info("[BOT] processing replies", zap.Int("count", len(pending)))

	var wg sync.WaitGroup
	for _, p := range pending {
		if ctx.Err() != nil {
			return
		}
		wg.Add(1)
		go func(pr PendingReply) {
			defer wg.Done()
			o.replyToMessage(ctx, pr)
		}(p)
	}
	wg.Wait()
}

// RunOnceLogin performs one-off login. Returns when complete.
func (o *Orchestrator) RunLogin(cookiePath string) error {
	return o.client.Login(cookiePath)
}
