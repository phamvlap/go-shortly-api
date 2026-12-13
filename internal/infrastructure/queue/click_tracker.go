package queue

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"log/slog"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/hibiken/asynq"
	"github.com/phamvlap/shortly-api/internal/application/ports"
)

const (
	defaultClickBufferSize      = 10000
	defaultClickBatchSize       = 200
	defaultClickFlushInterval   = time.Second
	defaultClickTaskMaxRetry    = 5
	defaultClickTaskTimeout     = 30 * time.Second
	defaultMaxRetryBatches      = 50
	defaultInitialRetryBackoff  = 200 * time.Millisecond
	defaultMaxRetryBackoff      = 5 * time.Second
	defaultEnqueueTimeout       = 3 * time.Second
	visitorHashTruncatedByteLen = 16
)

type clickBatchEnqueuer interface {
	EnqueueContext(ctx context.Context, task *asynq.Task, opts ...asynq.Option) (*asynq.TaskInfo, error)
}

type ClickTrackerConfig struct {
	BufferSize      int
	BatchSize       int
	FlushInterval   time.Duration
	TaskMaxRetry    int
	TaskTimeout     time.Duration
	VisitorSecret   []byte
	MaxRetryBatches int
	InitialBackoff  time.Duration
	MaxBackoff      time.Duration
	EnqueueTimeout  time.Duration
}

func (c ClickTrackerConfig) withDefaults() ClickTrackerConfig {
	if c.BufferSize <= 0 {
		c.BufferSize = defaultClickBufferSize
	}
	if c.BatchSize <= 0 {
		c.BatchSize = defaultClickBatchSize
	}
	if c.FlushInterval <= 0 {
		c.FlushInterval = defaultClickFlushInterval
	}
	if c.TaskMaxRetry < 0 {
		c.TaskMaxRetry = defaultClickTaskMaxRetry
	}
	if c.TaskTimeout <= 0 {
		c.TaskTimeout = defaultClickTaskTimeout
	}
	if c.MaxRetryBatches <= 0 {
		c.MaxRetryBatches = defaultMaxRetryBatches
	}
	if c.InitialBackoff <= 0 {
		c.InitialBackoff = defaultInitialRetryBackoff
	}
	if c.MaxBackoff <= 0 {
		c.MaxBackoff = defaultMaxRetryBackoff
	}
	if c.EnqueueTimeout <= 0 {
		c.EnqueueTimeout = defaultEnqueueTimeout
	}
	return c
}

type pendingBatch struct {
	payload []byte
	count   int
}

// ClickTracker implements ports.ClickTracker using an in-process bounded channel
// and a single micro-batcher goroutine that enqueues click:batch tasks to Asynq.
type ClickTracker struct {
	cfg      ClickTrackerConfig
	enqueuer clickBatchEnqueuer
	metrics  ports.ClickMetrics

	mu     sync.RWMutex
	closed bool
	ch     chan ports.RawClick
	done   chan struct{}

	// Owned exclusively by the batcher goroutine.
	cachedDay      string
	cachedDailyKey []byte
	retryQueue     []pendingBatch
	nextRetryAt    time.Time
	backoff        time.Duration
}

var _ ports.ClickTracker = (*ClickTracker)(nil)

func NewClickTracker(client *asynq.Client, cfg ClickTrackerConfig, metrics ports.ClickMetrics) *ClickTracker {
	return newClickTrackerWithEnqueuer(client, cfg, metrics)
}

func newClickTrackerWithEnqueuer(enqueuer clickBatchEnqueuer, cfg ClickTrackerConfig, metrics ports.ClickMetrics) *ClickTracker {
	cfg = cfg.withDefaults()
	if metrics == nil {
		metrics = ports.NoopClickMetrics{}
	}

	secretCopy := make([]byte, len(cfg.VisitorSecret))
	copy(secretCopy, cfg.VisitorSecret)
	cfg.VisitorSecret = secretCopy

	t := &ClickTracker{
		cfg:      cfg,
		enqueuer: enqueuer,
		metrics:  metrics,
		ch:       make(chan ports.RawClick, cfg.BufferSize),
		done:     make(chan struct{}),
	}

	go t.run()
	return t
}

// Track enqueues a raw click into the in-process buffer without blocking.
// If the buffer is full or the tracker is closed, the event is dropped.
func (t *ClickTracker) Track(event ports.RawClick) {
	t.mu.RLock()
	if t.closed {
		t.mu.RUnlock()
		t.metrics.IncDropped("closed")
		return
	}

	select {
	case t.ch <- event:
		t.metrics.IncTracked()
	default:
		t.metrics.IncDropped("buffer_full")
	}
	t.mu.RUnlock()
}

// Close stops accepting new events, flushes buffered events to Asynq, and waits
// until the batcher exits or ctx is canceled. Safe to call multiple times.
func (t *ClickTracker) Close(ctx context.Context) error {
	t.mu.Lock()
	if !t.closed {
		t.closed = true
		close(t.ch)
	}
	t.mu.Unlock()

	select {
	case <-t.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (t *ClickTracker) run() {
	defer close(t.done)

	ticker := time.NewTicker(t.cfg.FlushInterval)
	defer ticker.Stop()

	batch := make([]ClickItemV1, 0, t.cfg.BatchSize)

	for {
		select {
		case raw, ok := <-t.ch:
			if !ok {
				if len(batch) > 0 {
					t.flush(batch)
				}
				t.drainRetryQueue(true)
				return
			}

			batch = append(batch, t.enrich(raw))
			if len(batch) >= t.cfg.BatchSize {
				t.flush(batch)
				batch = batch[:0]
			}

		case <-ticker.C:
			t.drainRetryQueue(false)
			if len(batch) > 0 {
				t.flush(batch)
				batch = batch[:0]
			}
		}
	}
}

func (t *ClickTracker) enrich(raw ports.RawClick) ClickItemV1 {
	occurredAt := raw.OccurredAt.UTC()
	if occurredAt.IsZero() {
		occurredAt = time.Now().UTC()
	}

	return ClickItemV1{
		EventID:      raw.EventID,
		URLID:        raw.URLID,
		OccurredAt:   occurredAt,
		UserAgent:    raw.UserAgent,
		ReferrerHost: extractReferrerHost(raw.Referer),
		VisitorHash:  t.computeVisitorHash(occurredAt, raw.IPAddress, raw.UserAgent),
	}
}

func (t *ClickTracker) computeVisitorHash(occurredAt time.Time, ip, ua string) []byte {
	day := occurredAt.UTC().Format("2006-01-02")
	if t.cachedDay != day || len(t.cachedDailyKey) == 0 {
		t.cachedDailyKey = hmacSHA256(t.cfg.VisitorSecret, day)
		t.cachedDay = day
	}

	sum := hmacSHA256(t.cachedDailyKey, ip+"|"+ua)
	out := make([]byte, visitorHashTruncatedByteLen)
	copy(out, sum[:visitorHashTruncatedByteLen])
	return out
}

func hmacSHA256(key []byte, msg string) []byte {
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(msg))
	return mac.Sum(nil)
}

func extractReferrerHost(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}

	parsed, err := url.Parse(trimmed)
	if err != nil {
		return ""
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return ""
	}

	return strings.ToLower(strings.TrimSpace(parsed.Hostname()))
}

func (t *ClickTracker) flush(items []ClickItemV1) {
	if len(items) == 0 {
		return
	}

	t.metrics.ObserveBatchSize(len(items))

	payload, err := json.Marshal(ClickBatchV1{
		Version: ClickBatchVersion1,
		Events:  items,
	})
	if err != nil {
		slog.Error("marshal click batch failed", "count", len(items), "error", err)
		for range items {
			t.metrics.IncDropped("marshal_error")
		}
		return
	}

	pb := pendingBatch{payload: payload, count: len(items)}

	// If previous batches are waiting on backoff, try draining first if due;
	// otherwise preserve order by queueing behind them.
	if len(t.retryQueue) > 0 {
		t.drainRetryQueue(false)
		if len(t.retryQueue) > 0 {
			t.pushRetry(pb)
			return
		}
	}

	if err := t.enqueuePayload(pb.payload); err != nil {
		slog.Warn("enqueue click batch failed, buffering for retry", "count", pb.count, "error", err)
		t.pushRetry(pb)
		t.advanceBackoff()
	}
}

func (t *ClickTracker) drainRetryQueue(force bool) {
	if len(t.retryQueue) == 0 {
		return
	}
	if !force && time.Now().Before(t.nextRetryAt) {
		return
	}

	for len(t.retryQueue) > 0 {
		head := t.retryQueue[0]
		if err := t.enqueuePayload(head.payload); err != nil {
			slog.Warn("retry enqueue click batch failed", "count", head.count, "pending_batches", len(t.retryQueue), "error", err)
			if !force {
				t.advanceBackoff()
			}
			return
		}
		t.retryQueue = t.retryQueue[1:]
		t.backoff = 0
		t.nextRetryAt = time.Time{}
	}
}

func (t *ClickTracker) pushRetry(pb pendingBatch) {
	t.retryQueue = append(t.retryQueue, pb)
	for len(t.retryQueue) > t.cfg.MaxRetryBatches {
		dropped := t.retryQueue[0]
		t.retryQueue = t.retryQueue[1:]
		for range dropped.count {
			t.metrics.IncDropped("redis_outage")
		}
	}
}

func (t *ClickTracker) advanceBackoff() {
	if t.backoff <= 0 {
		t.backoff = t.cfg.InitialBackoff
	} else {
		t.backoff *= 2
		if t.backoff > t.cfg.MaxBackoff {
			t.backoff = t.cfg.MaxBackoff
		}
	}
	t.nextRetryAt = time.Now().Add(t.backoff)
}

func (t *ClickTracker) enqueuePayload(payload []byte) error {
	ctx, cancel := context.WithTimeout(context.Background(), t.cfg.EnqueueTimeout)
	defer cancel()

	start := time.Now()
	task := asynq.NewTask(TypeClickBatch, payload)
	_, err := t.enqueuer.EnqueueContext(
		ctx,
		task,
		asynq.Queue(QueueLow),
		asynq.MaxRetry(t.cfg.TaskMaxRetry),
		asynq.Timeout(t.cfg.TaskTimeout),
	)
	t.metrics.ObserveEnqueueDuration(time.Since(start))
	return err
}
