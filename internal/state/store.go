// Package state records per-feed notification baselines in memory or Valkey.
package state

import (
	"encoding/json"
	"errors"
	"sync"
	"time"
)

// These statuses distinguish a baseline being observed from one ready for delivery.
const (
	StatusWarming = "warming"
	StatusReady   = "ready"
)

// ErrNoState is returned by Store.GetFeedState when no state has been
// recorded yet for the given feed. Other errors indicate a transient or
// data-integrity failure and must NOT be treated as "first run".
var ErrNoState = errors.New("no stored state for feed")

// FeedState stores the last processed publication time and any warmup cutoff.
type FeedState struct {
	Version                  int       `json:"version"`
	Status                   string    `json:"status"`
	LastPublishedAt          time.Time `json:"last_published_at"`
	NotifyAfter              time.Time `json:"notify_after"`
	WarmupStableObservations int       `json:"warmup_stable_observations"`
}

// Store defines the interface for keeping track of processed items.
// GetFeedState returns ErrNoState if no entry exists; any other
// non-nil error indicates a backend failure.
type Store interface {
	GetFeedState(feedURL string) (FeedState, error)
	SetFeedState(feedURL string, state FeedState) error
}

// NewWarmingState records the first baseline observation without sending notifications.
func NewWarmingState(lastPublishedAt, notifyAfter time.Time) FeedState {
	return FeedState{
		Version:                  1,
		Status:                   StatusWarming,
		LastPublishedAt:          lastPublishedAt,
		NotifyAfter:              notifyAfter,
		WarmupStableObservations: 1,
	}
}

// NewReadyState allows notifications newer than the baseline, without an additional cutoff.
func NewReadyState(lastPublishedAt time.Time) FeedState {
	return NewReadyStateAfter(lastPublishedAt, time.Time{})
}

// NewReadyStateAfter retains the delivery cutoff when the baseline advances.
func NewReadyStateAfter(lastPublishedAt, notifyAfter time.Time) FeedState {
	return FeedState{
		Version:                  1,
		Status:                   StatusReady,
		LastPublishedAt:          lastPublishedAt,
		NotifyAfter:              notifyAfter,
		WarmupStableObservations: 0,
	}
}

// DecodeFeedState reads a versioned state or migrates a legacy RFC3339 baseline.
func DecodeFeedState(raw string) (FeedState, error) {
	var st FeedState
	if err := json.Unmarshal([]byte(raw), &st); err == nil {
		if st.Version == 0 {
			st.Version = 1
		}
		if st.Status == "" {
			return FeedState{}, errors.New("missing feed state status")
		}
		if st.Status != StatusWarming && st.Status != StatusReady {
			return FeedState{}, errors.New("unknown feed state status")
		}
		if st.LastPublishedAt.IsZero() {
			return FeedState{}, errors.New("missing feed state baseline")
		}
		return st, nil
	}

	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return FeedState{}, err
	}
	return NewReadyState(t), nil
}

// EncodeFeedState writes versioned JSON, defaulting an unset version to 1.
func EncodeFeedState(st FeedState) (string, error) {
	if st.Version == 0 {
		st.Version = 1
	}
	data, err := json.Marshal(st)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// MemoryStore keeps concurrent feed state in memory until the process exits.
type MemoryStore struct {
	mu   sync.RWMutex
	data map[string]FeedState
}

// NewMemoryStore creates an empty process-local store.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		data: make(map[string]FeedState),
	}
}

// GetFeedState returns ErrNoState if the process has not recorded the feed.
func (s *MemoryStore) GetFeedState(feedURL string) (FeedState, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	st, ok := s.data[feedURL]
	if !ok {
		return FeedState{}, ErrNoState
	}
	return st, nil
}

// SetFeedState replaces the snapshot for a feed URL and defaults its version.
func (s *MemoryStore) SetFeedState(feedURL string, st FeedState) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if st.Version == 0 {
		st.Version = 1
	}
	s.data[feedURL] = st
	return nil
}
