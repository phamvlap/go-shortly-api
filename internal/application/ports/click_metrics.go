package ports

import "time"

type ClickMetrics interface {
	IncTracked()
	IncDropped(reason string)
	IncBot(count int)
	ObserveBatchSize(size int)
	ObserveEnqueueDuration(d time.Duration)
	ObserveProcessDuration(d time.Duration)
}

type NoopClickMetrics struct{}

func (NoopClickMetrics) IncTracked()                          {}
func (NoopClickMetrics) IncDropped(string)                    {}
func (NoopClickMetrics) IncBot(int)                           {}
func (NoopClickMetrics) ObserveBatchSize(int)                 {}
func (NoopClickMetrics) ObserveEnqueueDuration(time.Duration) {}
func (NoopClickMetrics) ObserveProcessDuration(time.Duration) {}
