package ibadah

import "sync"

// Flags keeps explicit per-user choices; users without a choice inherit the
// environment-configured default. Replace this in-memory store with persistence
// when adding a database.
type Flags struct {
	mu      sync.RWMutex
	defaultEnabled bool
	users   map[string]bool
}

func NewFlags(defaultEnabled bool) *Flags {
	return &Flags{defaultEnabled: defaultEnabled, users: make(map[string]bool)}
}

func (f *Flags) Enabled(userID string) bool {
	f.mu.RLock()
	defer f.mu.RUnlock()
	enabled, ok := f.users[userID]
	if ok {
		return enabled
	}
	return f.defaultEnabled
}

func (f *Flags) Set(userID string, enabled bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.users[userID] = enabled
}
