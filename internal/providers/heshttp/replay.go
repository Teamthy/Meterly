package heshttp

import (
	"sync"
	"time"
)

// ReplayCache records signatures for ReplayWindow. Remember returns true
// if signature was already stored (a replay).
type ReplayCache interface {
	Remember(signature string, ttl time.Duration) (already bool)
}

// MemoryReplay is process-local. Without Redis, each API replica has its
// own window: a replay can succeed on another replica. Documented in the
// v1.1 spec.
type MemoryReplay struct {
	mu   sync.Mutex
	seen map[string]time.Time
	now  func() time.Time
}

func NewMemoryReplay() *MemoryReplay {
	return &MemoryReplay{seen: map[string]time.Time{}, now: time.Now}
}

func (m *MemoryReplay) Remember(signature string, ttl time.Duration) bool {
	if m == nil || signature == "" {
		return false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	if m.now != nil {
		now = m.now()
	}
	if m.seen == nil {
		m.seen = map[string]time.Time{}
	}
	for k, exp := range m.seen {
		if !exp.After(now) {
			delete(m.seen, k)
		}
	}
	if exp, ok := m.seen[signature]; ok && exp.After(now) {
		return true
	}
	if ttl <= 0 {
		ttl = ReplayWindow
	}
	m.seen[signature] = now.Add(ttl)
	return false
}

// NXSetter is the Redis SET NX EX primitive (implemented by ratelimit.Client).
type NXSetter interface {
	SetNX(key, value string, ttl time.Duration) (set bool, err error)
}

// RedisReplay stores signatures under meterly:hes:replay:<sig>. Redis
// errors fail open (Remember returns false); pair with MemoryReplay.
type RedisReplay struct {
	NX NXSetter
}

func (r *RedisReplay) Remember(signature string, ttl time.Duration) bool {
	if r == nil || r.NX == nil || signature == "" {
		return false
	}
	if ttl <= 0 {
		ttl = ReplayWindow
	}
	set, err := r.NX.SetNX("meterly:hes:replay:"+signature, "1", ttl)
	if err != nil {
		return false
	}
	return !set
}

type layeredReplay struct {
	layers []ReplayCache
}

// Layered remembers on every non-nil layer and reports a replay if any
// layer had already seen the signature.
func Layered(layers ...ReplayCache) ReplayCache {
	out := make([]ReplayCache, 0, len(layers))
	for _, l := range layers {
		if l != nil {
			out = append(out, l)
		}
	}
	if len(out) == 0 {
		return NewMemoryReplay()
	}
	if len(out) == 1 {
		return out[0]
	}
	return &layeredReplay{layers: out}
}

func (l *layeredReplay) Remember(signature string, ttl time.Duration) bool {
	seen := false
	for _, layer := range l.layers {
		if layer.Remember(signature, ttl) {
			seen = true
		}
	}
	return seen
}
