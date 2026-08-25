package cdcruntime_test

import (
	"changedatacapture/internal/cdcruntime"
	"context"
	"errors"
	"testing"
)

func TestShutdownStopsCancelledDelivery(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	calls := 0
	s := &cdcruntime.Scheduler{}
	err := s.Dispatch(ctx, 20, func() { calls++ })
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("取消后的调度没有返回取消状态: %v", err)
	}
	if calls != 0 {
		t.Fatalf("请求超时后后台调用数仍在增长: %d", calls)
	}
}
