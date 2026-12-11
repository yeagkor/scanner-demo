package entity

import (
	"context"
	"sync"
	"time"
)

type ipState struct {
	FailCount   int
	WindowStart time.Time
	BannedUntil *time.Time
}

type FailsLimiter struct {
	cancel context.CancelFunc
	wg     sync.WaitGroup

	mu       sync.Mutex
	ipStates map[string]*ipState

	maxFailsInWindow int
	windowDuration   time.Duration
	banDuration      time.Duration
	cleanupInterval  time.Duration
}

func NewFailsLimiter(maxFailsInWindow int, windowDuration, banDuration, cleanupInterval time.Duration) *FailsLimiter {
	return &FailsLimiter{
		ipStates:         make(map[string]*ipState),
		maxFailsInWindow: maxFailsInWindow,
		windowDuration:   windowDuration,
		banDuration:      banDuration,
		cleanupInterval:  cleanupInterval,
	}
}

func (l *FailsLimiter) Start(parent context.Context) {
	ctx, cancel := context.WithCancel(parent)

	l.cancel = cancel

	l.wg.Add(1)

	go l.cleanupLoop(ctx)
}

func (l *FailsLimiter) Stop() {
	l.cancel()

	l.wg.Wait()
}

func (l *FailsLimiter) IsBanned(clientIp string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	state, exists := l.ipStates[clientIp]
	if !exists || state.BannedUntil == nil {
		return false, 0
	}

	now := time.Now().UTC()

	if now.After(*state.BannedUntil) {
		delete(l.ipStates, clientIp)
		return false, 0
	}

	return true, state.BannedUntil.Sub(now)
}

func (l *FailsLimiter) OnSuccess(clientIp string) {
	l.mu.Lock()
	delete(l.ipStates, clientIp)
	l.mu.Unlock()
}

func (l *FailsLimiter) OnFailure(clientIp string) {
	now := time.Now().UTC()

	l.mu.Lock()
	defer l.mu.Unlock()

	state, exists := l.ipStates[clientIp]
	if !exists {
		l.ipStates[clientIp] = &ipState{
			FailCount:   1,
			WindowStart: now,
		}
		return
	}

	if state.BannedUntil != nil {
		if now.After(*state.BannedUntil) {
			l.ipStates[clientIp] = &ipState{
				FailCount:   1,
				WindowStart: now,
			}
		}
		return
	}

	if now.After(state.WindowStart.Add(l.windowDuration)) {
		l.ipStates[clientIp] = &ipState{
			FailCount:   1,
			WindowStart: now,
		}
		return
	}

	state.FailCount++

	if state.FailCount > l.maxFailsInWindow {
		bannedUntil := now.Add(l.banDuration)
		state.BannedUntil = &bannedUntil
	}
}

func (l *FailsLimiter) cleanupLoop(ctx context.Context) {
	defer l.wg.Done()

	ticker := time.NewTicker(l.cleanupInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			l.cleanup()
		}
	}
}

func (l *FailsLimiter) cleanup() {
	now := time.Now().UTC()

	l.mu.Lock()
	defer l.mu.Unlock()

	for ip, state := range l.ipStates {
		if (state.BannedUntil == nil || now.After(*state.BannedUntil)) &&
			now.After(state.WindowStart.Add(l.windowDuration)) {
			delete(l.ipStates, ip)
		}
	}
}
