package cdcruntime_test

import (
	"changedatacapture/internal/cdcruntime"
	"changedatacapture/internal/cdcstate"
	"errors"
	"testing"
)

type recorder struct{ events []string }

func (r *recorder) Publish(v string) { r.events = append(r.events, v) }
func TestCommitPublishesSuccessOnce(t *testing.T) {
	repo := &cdcstate.Repo{}
	pub := &recorder{}
	workErr := errors.New("write failed")
	rollbackErr := errors.New("rollback failed")
	err := cdcruntime.CommitAndNotify(repo, pub, func() error { return workErr }, nil, rollbackErr)
	if !errors.Is(err, workErr) {
		t.Fatalf("回滚错误覆盖了本地写入失败: %v", err)
	}
	if len(pub.events) != 0 || repo.Committed {
		t.Fatalf("本地失败回滚后仍发布了成功通知")
	}
	if err := cdcruntime.CommitAndNotify(repo, pub, func() error { return nil }, nil, nil); err != nil {
		t.Fatalf("提交成功后返回异常: %v", err)
	}
	if len(pub.events) != 1 || !repo.Committed {
		t.Fatalf("成功提交没有留下唯一成功通知: %v", pub.events)
	}
}
