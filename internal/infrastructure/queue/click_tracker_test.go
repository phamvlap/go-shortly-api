package queue

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/google/uuid"
	"github.com/hibiken/asynq"
	"github.com/phamvlap/shortly-api/internal/application/ports"
)

type spyClickMetrics struct {
	mu              sync.Mutex
	tracked         int
	droppedByReason map[string]int
	batchSizes      []int
	enqueues        int
}

func newSpyClickMetrics() *spyClickMetrics {
	return &spyClickMetrics{droppedByReason: make(map[string]int)}
}

func (m *spyClickMetrics) IncTracked() {
	m.mu.Lock()
	m.tracked++
	m.mu.Unlock()
}

func (m *spyClickMetrics) IncDropped(reason string) {
	m.mu.Lock()
	m.droppedByReason[reason]++
	m.mu.Unlock()
}

func (m *spyClickMetrics) IncBot(int) {}

func (m *spyClickMetrics) ObserveBatchSize(size int) {
	m.mu.Lock()
	m.batchSizes = append(m.batchSizes, size)
	m.mu.Unlock()
}

func (m *spyClickMetrics) ObserveEnqueueDuration(time.Duration) {
	m.mu.Lock()
	m.enqueues++
	m.mu.Unlock()
}

func (m *spyClickMetrics) ObserveProcessDuration(time.Duration) {}

func (m *spyClickMetrics) dropped(reason string) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.droppedByReason[reason]
}

type fakeEnqueuer struct {
	mu       sync.Mutex
	tasks    []*asynq.Task
	fail     atomic.Bool
	blockCh  chan struct{}
	notifyCh chan struct{}
}

func (f *fakeEnqueuer) EnqueueContext(_ context.Context, task *asynq.Task, _ ...asynq.Option) (*asynq.TaskInfo, error) {
	if f.blockCh != nil {
		<-f.blockCh
	}
	if f.fail.Load() {
		return nil, errors.New("redis down")
	}
	f.mu.Lock()
	f.tasks = append(f.tasks, task)
	f.mu.Unlock()
	if f.notifyCh != nil {
		select {
		case f.notifyCh <- struct{}{}:
		default:
		}
	}
	return &asynq.TaskInfo{}, nil
}

func (f *fakeEnqueuer) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.tasks)
}

func TestClickTracker_AsynqBatchEnqueueAndPrivacy(t *testing.T) {
	mr := miniredis.RunT(t)
	opt := asynq.RedisClientOpt{Addr: mr.Addr()}

	client := asynq.NewClient(opt)
	defer client.Close()
	inspector := asynq.NewInspector(opt)
	defer inspector.Close()

	metrics := newSpyClickMetrics()
	tracker := NewClickTracker(client, ClickTrackerConfig{
		BufferSize:    100,
		BatchSize:     2,
		FlushInterval: 10 * time.Second,
		TaskMaxRetry:  5,
		TaskTimeout:   30 * time.Second,
		VisitorSecret: []byte("0123456789abcdef0123456789abcdef"),
	}, metrics)

	rawIP := "203.0.113.42"
	day1 := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)
	day2 := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)

	id1 := uuid.New()
	id2 := uuid.New()
	urlID := uuid.New()

	tracker.Track(ports.RawClick{
		EventID:    id1,
		URLID:      urlID,
		IPAddress:  rawIP,
		UserAgent:  "Mozilla/5.0 Chrome/131",
		Referer:    "https://WWW.Google.com:443/search?q=private",
		OccurredAt: day1,
	})
	tracker.Track(ports.RawClick{
		EventID:    id2,
		URLID:      urlID,
		IPAddress:  rawIP,
		UserAgent:  "Mozilla/5.0 Chrome/131",
		Referer:    "javascript:alert(1)",
		OccurredAt: day2,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := tracker.Close(ctx); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	tasks, err := inspector.ListPendingTasks(QueueLow)
	if err != nil {
		t.Fatalf("ListPendingTasks failed: %v", err)
	}
	if len(tasks) != 1 {
		t.Fatalf("expected 1 pending task in QueueLow, got %d", len(tasks))
	}

	task := tasks[0]
	if task.Type != TypeClickBatch || task.Queue != QueueLow || task.MaxRetry != 5 || task.Timeout != 30*time.Second || task.Retention != 0 {
		t.Fatalf("unexpected task options: type=%q queue=%q maxRetry=%d timeout=%v retention=%v",
			task.Type, task.Queue, task.MaxRetry, task.Timeout, task.Retention)
	}

	// Raw IP must never appear anywhere in serialized Redis payload.
	if strings.Contains(string(task.Payload), rawIP) {
		t.Fatalf("raw IP leaked into Asynq payload: %s", string(task.Payload))
	}

	var batch ClickBatchV1
	if err := json.Unmarshal(task.Payload, &batch); err != nil {
		t.Fatalf("unmarshal payload failed: %v", err)
	}
	if batch.Version != ClickBatchVersion1 || len(batch.Events) != 2 {
		t.Fatalf("unexpected batch: %+v", batch)
	}
	if batch.Events[0].ReferrerHost != "www.google.com" {
		t.Fatalf("expected referrer_host www.google.com, got %q", batch.Events[0].ReferrerHost)
	}
	if batch.Events[1].ReferrerHost != "" {
		t.Fatalf("expected empty referrer_host for javascript: URL, got %q", batch.Events[1].ReferrerHost)
	}
	if len(batch.Events[0].VisitorHash) != 16 || len(batch.Events[1].VisitorHash) != 16 {
		t.Fatalf("expected 16-byte visitor hashes, got %d and %d", len(batch.Events[0].VisitorHash), len(batch.Events[1].VisitorHash))
	}
	if bytes.Equal(batch.Events[0].VisitorHash, batch.Events[1].VisitorHash) {
		t.Fatal("expected visitor_hash to rotate across UTC days for the same IP+UA")
	}
}

func TestClickTracker_TimerFlushAndShutdownDrain(t *testing.T) {
	enq := &fakeEnqueuer{notifyCh: make(chan struct{}, 10)}
	tracker := newClickTrackerWithEnqueuer(enq, ClickTrackerConfig{
		BufferSize:    100,
		BatchSize:     50,
		FlushInterval: 20 * time.Millisecond,
		VisitorSecret: []byte("0123456789abcdef0123456789abcdef"),
	}, nil)

	// 1. Timer flush for sub-batch-size event
	tracker.Track(ports.RawClick{
		EventID:    uuid.New(),
		URLID:      uuid.New(),
		IPAddress:  "198.51.100.1",
		UserAgent:  "UA",
		OccurredAt: time.Now().UTC(),
	})

	select {
	case <-enq.notifyCh:
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for ticker flush")
	}

	if enq.count() != 1 {
		t.Fatalf("expected 1 flushed batch, got %d", enq.count())
	}

	// 2. Shutdown drain flushes remaining buffered events without waiting for ticker
	tracker.Track(ports.RawClick{
		EventID:    uuid.New(),
		URLID:      uuid.New(),
		IPAddress:  "198.51.100.2",
		UserAgent:  "UA",
		OccurredAt: time.Now().UTC(),
	})

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := tracker.Close(ctx); err != nil {
		t.Fatalf("Close failed: %v", err)
	}
	if enq.count() != 2 {
		t.Fatalf("expected 2 batches after shutdown drain, got %d", enq.count())
	}

	// 3. Late Track after Close must not panic; Close is idempotent
	tracker.Track(ports.RawClick{EventID: uuid.New(), URLID: uuid.New(), OccurredAt: time.Now().UTC()})
	if err := tracker.Close(ctx); err != nil {
		t.Fatalf("second Close failed: %v", err)
	}
}

func TestClickTracker_BufferFullNeverBlocks(t *testing.T) {
	blockCh := make(chan struct{})
	enq := &fakeEnqueuer{blockCh: blockCh}
	metrics := newSpyClickMetrics()

	tracker := newClickTrackerWithEnqueuer(enq, ClickTrackerConfig{
		BufferSize:    2,
		BatchSize:     1,
		FlushInterval: time.Hour,
		VisitorSecret: []byte("0123456789abcdef0123456789abcdef"),
	}, metrics)

	// Send many events while batcher is blocked in EnqueueContext.
	// Track must never block.
	done := make(chan struct{})
	go func() {
		for range 50 {
			tracker.Track(ports.RawClick{EventID: uuid.New(), URLID: uuid.New(), OccurredAt: time.Now().UTC()})
		}
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Track blocked when buffer was full")
	}

	if metrics.dropped("buffer_full") == 0 {
		t.Fatal("expected buffer_full drops to be recorded")
	}

	close(blockCh)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := tracker.Close(ctx); err != nil {
		t.Fatalf("Close failed: %v", err)
	}
}

func TestClickTracker_RedisOutageRetryAndDropOldest(t *testing.T) {
	enq := &fakeEnqueuer{notifyCh: make(chan struct{}, 10)}
	enq.fail.Store(true)
	metrics := newSpyClickMetrics()

	tracker := newClickTrackerWithEnqueuer(enq, ClickTrackerConfig{
		BufferSize:      100,
		BatchSize:       1,
		FlushInterval:   15 * time.Millisecond,
		MaxRetryBatches: 2,
		InitialBackoff:  10 * time.Millisecond,
		MaxBackoff:      20 * time.Millisecond,
		VisitorSecret:   []byte("0123456789abcdef0123456789abcdef"),
	}, metrics)

	// Produce 4 batches while Redis is down; MaxRetryBatches=2 means 2 oldest drop.
	for range 4 {
		tracker.Track(ports.RawClick{EventID: uuid.New(), URLID: uuid.New(), OccurredAt: time.Now().UTC()})
	}

	deadline := time.Now().Add(time.Second)
	for metrics.dropped("redis_outage") < 2 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if got := metrics.dropped("redis_outage"); got != 2 {
		t.Fatalf("expected 2 dropped events on retry queue overflow, got %d", got)
	}

	// Redis recovers: the 2 surviving batches should flush.
	enq.fail.Store(false)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := tracker.Close(ctx); err != nil {
		t.Fatalf("Close failed: %v", err)
	}
	if enq.count() != 2 {
		t.Fatalf("expected 2 recovered batches enqueued, got %d", enq.count())
	}
}

func TestExtractReferrerHost(t *testing.T) {
	tests := []struct {
		raw  string
		want string
	}{
		{"", ""},
		{"   ", ""},
		{"https://Google.COM/search?q=1", "google.com"},
		{"http://Sub.Example.org:8080/a/b", "sub.example.org"},
		{"javascript:alert(1)", ""},
		{"ftp://files.example.com/a", ""},
		{"://not-a-url", ""},
	}
	for _, tc := range tests {
		if got := extractReferrerHost(tc.raw); got != tc.want {
			t.Fatalf("extractReferrerHost(%q) = %q, want %q", tc.raw, got, tc.want)
		}
	}
}
