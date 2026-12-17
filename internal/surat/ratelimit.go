package surat

import (
	"sync"
	"time"
)

// Limiter is an in-memory per-key sliding window limiter.
// Two windows: hourly and daily. Resets on restart.
type Limiter struct {
	mu     sync.Mutex
	hits   map[string][]time.Time
	perHr  int
	perDay int
}

func NewLimiter(perHour, perDay int) *Limiter {
	l := &Limiter{hits: map[string][]time.Time{}, perHr: perHour, perDay: perDay}
	go l.sweep()
	return l
}

// Allow reports whether key may submit now.
func (l *Limiter) Allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-24 * time.Hour)

	kept := l.hits[key][:0]
	for _, t := range l.hits[key] {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	l.hits[key] = kept

	hourAgo := now.Add(-time.Hour)
	hourCount, dayCount := 0, len(kept)
	for _, t := range kept {
		if t.After(hourAgo) {
			hourCount++
		}
	}

	if dayCount >= l.perDay {
		oldest := kept[0]
		return false, time.Until(oldest.Add(24 * time.Hour))
	}
	if hourCount >= l.perHr {
		for _, t := range kept {
			if t.After(hourAgo) {
				return false, time.Until(t.Add(time.Hour))
			}
		}
	}

	l.hits[key] = append(l.hits[key], now)
	return true, 0
}

func (l *Limiter) sweep() {
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		l.mu.Lock()
		cutoff := time.Now().Add(-24 * time.Hour)
		for key, times := range l.hits {
			kept := times[:0]
			for _, t := range times {
				if t.After(cutoff) {
					kept = append(kept, t)
				}
			}
			if len(kept) == 0 {
				delete(l.hits, key)
			} else {
				l.hits[key] = kept
			}
		}
		l.mu.Unlock()
	}
}
