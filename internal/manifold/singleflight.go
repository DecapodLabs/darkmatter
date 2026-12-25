package manifold

import "sync"

type sfCall[T any] struct {
	wg  sync.WaitGroup
	val T
	err error
}

// SingleflightGroup deduplicates concurrent in-flight executions for the same key.
// It uses only the Go standard library and safely releases waiters even if fn panics.
type SingleflightGroup[T any] struct {
	mu    sync.Mutex
	calls map[string]*sfCall[T]
}

// Do executes fn at most once for any concurrent callers sharing key, returning
// the shared result and whether the result was shared across multiple callers.
func (g *SingleflightGroup[T]) Do(key string, fn func() (T, error)) (T, error, bool) {
	g.mu.Lock()
	if g.calls == nil {
		g.calls = make(map[string]*sfCall[T])
	}
	if c, ok := g.calls[key]; ok {
		g.mu.Unlock()
		c.wg.Wait()
		return c.val, c.err, true
	}
	c := &sfCall[T]{}
	c.wg.Add(1)
	g.calls[key] = c
	g.mu.Unlock()

	defer func() {
		g.mu.Lock()
		delete(g.calls, key)
		g.mu.Unlock()
		c.wg.Done()
	}()

	c.val, c.err = fn()
	return c.val, c.err, false
}
