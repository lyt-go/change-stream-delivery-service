package cdcruntime_test

import (
	"changedatacapture/internal/cdcruntime"
	"changedatacapture/internal/cdcstate"
	"errors"
	"testing"
)

func TestBatchDeliveryReleasesResourcesOnFailure(t *testing.T) {
	pool := cdcstate.NewPool(2)
	if err := cdcruntime.ProcessSegments(pool, 3, -1); err != nil {
		t.Fatalf("正常三段处理提前耗尽连接: %v", err)
	}
	if err := cdcruntime.ProcessSegments(pool, 3, 1); !errors.Is(err, cdcruntime.ErrSegment) {
		t.Fatalf("批次失败没有保留原始下游错误: %v", err)
	}
	if pool.OpenCount() != 0 {
		t.Fatalf("失败批次结束后连接仍未释放: %d", pool.OpenCount())
	}
	single := cdcstate.NewPool(1)
	single.CloseErr = errors.New("close failed")
	h, err := single.Open()
	if err != nil {
		t.Fatalf("释放验证前无法打开连接: %v", err)
	}
	_ = h.Close()
	single.CloseErr = nil
	if _, err := single.Open(); err != nil {
		t.Fatalf("关闭报错后连接槽位没有归还: %v", err)
	}
}
