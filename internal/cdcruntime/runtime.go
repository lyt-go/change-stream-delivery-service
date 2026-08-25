package cdcruntime

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"changedatacapture/internal/cdcstate"
)

type Projector struct {
	mu   sync.RWMutex
	last map[string][]string
}

func copySnapshot(in map[string][]string) map[string][]string {
	out := map[string][]string{}
	for k, v := range in {
		out[k] = append([]string(nil), v...)
	}
	return out
}
func (p *Projector) Build(in map[string][]string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.last = copySnapshot(in)
}
func (p *Projector) View() map[string][]string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return copySnapshot(p.last)
}

func Restore(ctx context.Context, events []string) ([]string, error) {
	out, errs := cdcstate.Stream(events)
	var got []string
	for out != nil || errs != nil {
		select {
		case v, ok := <-out:
			if !ok {
				out = nil
			} else {
				got = append(got, v)
			}
		case err, ok := <-errs:
			if !ok {
				errs = nil
			} else if err != nil {
				return nil, err
			}
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	return got, nil
}

type Checkpoint struct{ Position int }

func Deliver(cp *Checkpoint, op func() error) error {
	for attempt := 0; attempt < 2; attempt++ {
		err := cdcstate.Normalize(op())
		if err == nil {
			cp.Position++
			return nil
		}
		var temp *cdcstate.TemporaryError
		if !errors.As(err, &temp) {
			return err
		}
	}
	return errors.New("delivery retries exhausted")
}

func ValidateDefault(value string) error {
	schema := cdcstate.LoadDefault()
	schema.Rules["required"] = true
	checker := cdcstate.NewChecker(schema)
	return checker.Check(value)
}
func ValidateOptional(value string) error {
	checker := cdcstate.NewChecker(nil)
	if checker == nil {
		return nil
	}
	return checker.Check(value)
}

func Poll(ctx context.Context, c *cdcstate.Client, value string) (string, error) {
	return c.Fetch(ctx, value)
}

type Archive struct {
	mu     sync.RWMutex
	values map[string][]byte
}

func NewArchive() *Archive { return &Archive{values: map[string][]byte{}} }
func (a *Archive) Add(id string, v []byte) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.values[id] = append([]byte(nil), v...)
}
func (a *Archive) Get(id string) []byte {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return append([]byte(nil), a.values[id]...)
}

var ErrSegment = errors.New("segment processing failed")

func ProcessSegments(pool *cdcstate.Pool, count, failAt int) error {
	for i := 0; i < count; i++ {
		h, e := pool.Open()
		if e != nil {
			return e
		}
		// Close each handle as soon as its segment is done so connections are
		// returned to the pool per batch instead of all at once on return; a
		// failing close must never mask the original downstream error.
		if i == failAt {
			_ = h.Close()
			return ErrSegment
		}
		if e := h.Close(); e != nil {
			return e
		}
	}
	return nil
}

type Effect interface{ Do(string) error }

func RetryDelivery(effect Effect, id string) error {
	key := "event:" + id
	for attempt := 0; attempt < 2; attempt++ {
		if err := effect.Do(key); err != nil {
			if attempt == 1 {
				return err
			}
			continue
		}
	}
	return nil
}

type Scheduler struct{ worker cdcstate.Worker }

func (s *Scheduler) Dispatch(ctx context.Context, attempts int, call func()) error {
	return s.worker.Run(ctx, attempts, call)
}

type Publisher interface{ Publish(string) }

func CommitAndNotify(repo *cdcstate.Repo, p Publisher, work func() error, commitErr, rollbackErr error) error {
	if err := repo.Execute(work, commitErr, rollbackErr); err != nil {
		return err
	}
	p.Publish("success")
	return nil
}

func Detail(version int, status string) string { return fmt.Sprintf("%d:%s", version, status) }
