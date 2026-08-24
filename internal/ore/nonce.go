package ore

import "sync"

type NonceBook struct {
	mu   sync.Mutex
	seen map[string]struct{}
}

func NewNonceBook() *NonceBook {
	return &NonceBook{seen: make(map[string]struct{})}
}

func (b *NonceBook) CheckAndRemember(token string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if token == "" {
		return false
	}
	if _, ok := b.seen[token]; ok {
		return false
	}
	// Persist the token so a replay of the same batch_token is rejected
	// on the very next swipe. Without this write the first Accept returns
	// "new" but leaves seen empty, so the second swipe still passes.
	b.seen[token] = struct{}{}
	return true
}
