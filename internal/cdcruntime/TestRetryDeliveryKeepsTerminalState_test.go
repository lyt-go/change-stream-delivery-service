package cdcruntime_test

import (
	"changedatacapture/internal/cdcruntime"
	"changedatacapture/internal/cdcstate"
	"errors"
	"testing"
)

type dedupEffect struct {
	seen        map[string]bool
	sideEffects int
	calls       int
}

func (e *dedupEffect) Do(key string) error {
	e.calls++
	if !e.seen[key] {
		e.seen[key] = true
		e.sideEffects++
	}
	if e.calls == 1 {
		return errors.New("retry")
	}
	return nil
}
func TestRetryDeliveryKeepsTerminalState(t *testing.T) {
	e := &dedupEffect{seen: map[string]bool{}}
	if err := cdcruntime.RetryDelivery(e, "evt-8"); err != nil {
		t.Fatalf("重试成功仍返回失败: %v", err)
	}
	if e.sideEffects != 1 {
		t.Fatalf("同一事件重试执行了多次下游副作用: %d", e.sideEffects)
	}
	s := &cdcstate.VersionStore{}
	s.Apply(2, "completed")
	s.Apply(1, "running")
	v, status := s.Snapshot()
	if v != 2 || status != "completed" {
		t.Fatalf("延迟回调把完成状态退回处理中: %s", cdcruntime.Detail(v, status))
	}
}
