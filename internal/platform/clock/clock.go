package clock

import (
	"sync"
	"time"
)

type TimeSource interface {
	UTCNow() time.Time
}

type UTCSource struct {
	read func() time.Time
}

func NewUTCSource() UTCSource {
	return UTCSource{read: time.Now}
}

func (source UTCSource) UTCNow() time.Time {
	return source.read().UTC()
}

type ManualTimeline struct {
	lock    sync.RWMutex
	current time.Time
}

func NewManualTimeline(start time.Time) *ManualTimeline {
	return &ManualTimeline{current: start.UTC()}
}

func (timeline *ManualTimeline) UTCNow() time.Time {
	timeline.lock.RLock()
	defer timeline.lock.RUnlock()
	return timeline.current
}

func (timeline *ManualTimeline) Elapse(delta time.Duration) time.Time {
	timeline.lock.Lock()
	defer timeline.lock.Unlock()
	timeline.current = timeline.current.Add(delta)
	return timeline.current
}
