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

// ClickTrackerConfig configures the in-process click micro-batcher and Asynq enqueue behavior.
// Zero or negative values fall back to package defaults in withDefaults (except TaskMaxRetry,
// where 0 explicitly disables retries).
type ClickTrackerConfig struct {
	// BufferSize is the capacity of the in-process channel buffering raw clicks
	// before the batcher goroutine consumes them. Excess clicks are dropped non-blockingly.
	// Defaults to 10000.
	BufferSize int

	// BatchSize is the maximum number of clicks packed into a single click:batch Asynq task
	// before flushing immediately. Defaults to 200.
	BatchSize int

	// FlushInterval is the maximum duration a partial batch waits before being flushed,
	// and the tick cadence for draining the in-memory retry queue. Defaults to 1s.
	FlushInterval time.Duration

	// TaskMaxRetry is the maximum number of times the Asynq worker retries a failed
	// click:batch task (0 disables retries). Defaults to 5 if negative.
	TaskMaxRetry int

	// TaskTimeout is the execution deadline enforced by Asynq on the worker for
	// processing a single click:batch task. Defaults to 30s.
	TaskTimeout time.Duration

	// VisitorSecret is the HMAC-SHA256 secret used to derive daily rotating keys
	// for privacy-preserving visitor hashes. Must be shared across all API instances.
	VisitorSecret []byte

	// MaxRetryBatches is the maximum number of serialized batches kept in memory
	// when Redis/Asynq enqueueing fails; oldest batches are dropped first when full.
	// Defaults to 50.
	MaxRetryBatches int

	// InitialBackoff is the initial wait duration before retrying a failed enqueue
	// to Asynq, doubling on each consecutive failure. Defaults to 200ms.
	InitialBackoff time.Duration

	// MaxBackoff caps the exponential backoff delay between failed enqueue retries.
	// Defaults to 5s.
	MaxBackoff time.Duration

	// EnqueueTimeout is the per-attempt context timeout for enqueuing a batch task
	// to Asynq/Redis. Defaults to 3s.
	EnqueueTimeout time.Duration
}

// withDefaults returns a copy of the config with zero/invalid fields replaced by package defaults.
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

// NewClickTracker constructs a ClickTracker backed by the given Asynq client and starts
// its background micro-batcher goroutine. Call Close during shutdown to flush buffered clicks.
func NewClickTracker(client *asynq.Client, cfg ClickTrackerConfig, metrics ports.ClickMetrics) *ClickTracker {
	return newClickTrackerWithEnqueuer(client, cfg, metrics)
}

// newClickTrackerWithEnqueuer initializes a ClickTracker with an injectable enqueuer (for testing),
// defensively copies VisitorSecret, allocates the bounded click channel, and launches run().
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

// run is the single background micro-batcher loop. It reads raw clicks from t.ch,
// enriches and appends them to a reusable batch slice, and flushes whenever BatchSize
// is reached or FlushInterval ticks. On channel close, it flushes any remaining events
// and performs a best-effort drain of the retry queue before closing t.done.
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

// enrich converts a RawClick into a serializable ClickItemV1 by normalizing OccurredAt
// to UTC, extracting the lowercase referrer hostname, and computing the daily visitor hash.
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

// computeVisitorHash derives a privacy-preserving 16-byte visitor identifier using a
// two-step HMAC-SHA256: first a daily key from VisitorSecret + UTC date (cached per day
// on the batcher goroutine), then HMAC of "ip|ua" truncated to 16 bytes.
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

// hmacSHA256 computes the raw 32-byte HMAC-SHA256 digest of msg using key.
func hmacSHA256(key []byte, msg string) []byte {
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(msg))
	return mac.Sum(nil)
}

// extractReferrerHost parses a raw Referer header and returns its lowercase hostname
// for valid http/https URLs, or an empty string otherwise.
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

// flush marshals a batch of enriched clicks into a ClickBatchV1 JSON payload and enqueues
// it to Asynq. If prior batches are already buffered for retry, it attempts to drain them
// first to preserve FIFO ordering; on enqueue failure, the batch is pushed onto retryQueue
// and exponential backoff is advanced.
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

// drainRetryQueue attempts to re-enqueue buffered batches in FIFO order. Unless force is
// true (used during shutdown), it returns early while nextRetryAt backoff is still active.
// On success, backoff state resets; on failure, draining stops at the failing head batch.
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

// pushRetry appends a failed batch to the in-memory retry queue and evicts the oldest
// batches when MaxRetryBatches is exceeded, recording "redis_outage" drops for evicted events.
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

// advanceBackoff doubles the retry delay (starting from InitialBackoff, capped at MaxBackoff)
// and schedules nextRetryAt for the next retry attempt.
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

// enqueuePayload submits a single serialized click:batch task to Asynq's low-priority queue
// with a bounded EnqueueTimeout, configured TaskMaxRetry/TaskTimeout, and latency metrics.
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
