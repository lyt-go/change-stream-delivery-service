package cdcstate

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

type SnapshotStore struct {
	mu      sync.RWMutex
	batches map[string][]string
}

func NewSnapshotStore() *SnapshotStore { return &SnapshotStore{batches: map[string][]string{}} }
func cloneStrings(v []string) []string { return append([]string(nil), v...) }
func (s *SnapshotStore) PutBatch(id string, events []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.batches[id] = cloneStrings(events)
}
func (s *SnapshotStore) Snapshot() map[string][]string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := map[string][]string{}
	for k, v := range s.batches {
		out[k] = cloneStrings(v)
	}
	return out
}

var ErrBadEvent = errors.New("bad change event")

func Stream(events []string) (<-chan string, <-chan error) {
	out := make(chan string)
	errs := make(chan error, 1)
	go func() {
		defer close(out)
		defer close(errs)
		for _, e := range events {
			if e == "" {
				errs <- ErrBadEvent
				return
			}
			out <- e
		}
	}()
	return out, errs
}

type RejectError struct{ Reason string }

func (e *RejectError) Error() string { return "rejected: " + e.Reason }

type TemporaryError struct{ Reason string }

func (e *TemporaryError) Error() string { return "temporary: " + e.Reason }
func Normalize(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("delivery failed: %w", err)
}

type Schema struct{ Rules map[string]bool }

func LoadDefault() *Schema { return &Schema{Rules: map[string]bool{"required": true}} }

type Checker interface{ Check(string) error }
type ruleChecker struct{ schema *Schema }

func (c *ruleChecker) Check(v string) error {
	if c.schema.Rules["required"] && v == "" {
		return ErrBadEvent
	}
	return nil
}
func NewChecker(schema *Schema) Checker {
	if schema == nil {
		return nil
	}
	return &ruleChecker{schema: schema}
}

type Client struct{}

func (c *Client) Fetch(ctx context.Context, value string) (string, error) {
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	default:
		return value, nil
	}
}

type Decoder struct{ buf []byte }

func (d *Decoder) Decode(v string) []byte {
	d.buf = append(d.buf[:0], []byte(v)...)
	return append([]byte(nil), d.buf...)
}

type Pool struct {
	mu        sync.Mutex
	open, max int
	CloseErr  error
}

func NewPool(max int) *Pool { return &Pool{max: max} }
func (p *Pool) Open() (*Handle, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.open >= p.max {
		return nil, errors.New("connections exhausted")
	}
	p.open++
	return &Handle{p: p}, nil
}
func (p *Pool) OpenCount() int { p.mu.Lock(); defer p.mu.Unlock(); return p.open }

type Handle struct {
	p    *Pool
	once sync.Once
}

func (h *Handle) Close() error {
	var err error
	h.once.Do(func() { h.p.mu.Lock(); h.p.open--; err = h.p.CloseErr; h.p.mu.Unlock() })
	return err
}

type VersionStore struct {
	mu      sync.Mutex
	version int
	status  string
}

func (s *VersionStore) Apply(version int, status string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if version < s.version {
		return
	}
	s.version = version
	s.status = status
}
func (s *VersionStore) Snapshot() (int, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.version, s.status
}

type Worker struct{}

func (w *Worker) Run(ctx context.Context, attempts int, call func()) error {
	for i := 0; i < attempts; i++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			call()
		}
	}
	return nil
}

type Repo struct{ Committed bool }

func (r *Repo) Execute(work func() error, commitErr, rollbackErr error) (err error) {
	if err = work(); err != nil {
		// Original write/commit failure is the primary receipt. A rollback
		// failure is only surfaced alongside it, never in place of it.
		if rollbackErr != nil {
			return fmt.Errorf("%w (rollback also failed: %v)", err, rollbackErr)
		}
		return err
	}
	if commitErr != nil {
		// Commit failed: same rule — keep the commit failure, attach rollback if any.
		if rollbackErr != nil {
			return fmt.Errorf("%w (rollback also failed: %v)", commitErr, rollbackErr)
		}
		return commitErr
	}
	r.Committed = true
	return nil
}
