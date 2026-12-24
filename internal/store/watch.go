package store

import "sync"

// hub wakes waiting requests and workers inside this process, so nothing has to
// ask the database again and again whether something changed. Another process,
// such as an admin command, is not heard; every waiter therefore also looks
// again after a few seconds.
type hub struct {
	mu      sync.Mutex
	waiting map[string]*waiters
}
type waiters struct {
	changed chan struct{}
	count   int
}

// queueKey names new or finished work; every other key is a run ID.
const queueKey = ""

func (h *hub) watch(key string) (<-chan struct{}, func()) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.waiting == nil {
		h.waiting = map[string]*waiters{}
	}
	w := h.waiting[key]
	if w == nil {
		w = &waiters{changed: make(chan struct{})}
		h.waiting[key] = w
	}
	w.count++
	return w.changed, sync.OnceFunc(func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		if w.count--; w.count == 0 && h.waiting[key] == w {
			delete(h.waiting, key)
		}
	})
}

func (h *hub) wake(keys ...string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, key := range keys {
		if w := h.waiting[key]; w != nil {
			close(w.changed)
			delete(h.waiting, key)
		}
	}
}

// Watch returns a channel that closes at the next change to a run, and a function
// that ends the wait. Get it before reading the run, so that no change is missed in
// between.
func (s *Store) Watch(runID string) (<-chan struct{}, func()) { return s.hub.watch(runID) }

// WatchQueue does the same for work that may be ready to claim.
func (s *Store) WatchQueue() (<-chan struct{}, func()) { return s.hub.watch(queueKey) }
