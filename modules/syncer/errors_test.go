package syncer

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

// 钉住 2026-11-28 事故的语义：只有真实不一致才允许回滚；
// PG 连接耗尽一类的普通错误必须只重试，不能触发 Rollback。
func TestShouldRollback(t *testing.T) {
	dbErr := errors.New("FATAL: sorry, too many clients already (SQLSTATE 53300)")
	forkErr := inconsistencyError("链分叉: %s ParentKeys not match %s Keys", "6584800", "6584801")
	taskErr := inconsistencyError("任务高度 %s 缺失", "capital")

	require.False(t, shouldRollback(nil))
	require.False(t, shouldRollback(dbErr))
	require.False(t, shouldRollback(fmt.Errorf("GetSyncSyncerEpochs: %w", dbErr)),
		"DB 错误即使被 fmt.Errorf 包裹也不能回滚")

	require.True(t, shouldRollback(forkErr))
	require.True(t, shouldRollback(fmt.Errorf("CheckConsistency: %w", forkErr)),
		"不一致错误被包裹后仍要能识别")
	require.True(t, shouldRollback(taskErr))
	require.ErrorIs(t, forkErr, ErrInconsistent)
	require.Contains(t, forkErr.Error(), "链分叉", "原始错误信息要保留给值班人看")
}
