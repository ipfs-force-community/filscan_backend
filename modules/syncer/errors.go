package syncer

import (
	"errors"
	"fmt"
)

// ErrInconsistent 标记「真实链分叉 / 任务覆盖不一致」这一类错误。
//
// 2026-11-28 事故：PG 连接耗尽时，一致性检查的 GetSyncSyncerEpochs /
// GetSyncTasksEpochs 会返回连接错误，sync() 却把任何错误都当成链不一致去调用
// Rollback；回滚的 DELETE 同样拿不到连接，于是日志刷出 "回滚失败"。
// 这类错误应当只是重试，绝不能回滚数据。
var ErrInconsistent = errors.New("chain inconsistent")

// inconsistencyError 构造一个可被 shouldRollback 识别的一致性错误。
// 所有「真的需要回滚」的判定点都必须用它，避免再次混入普通 DB/网络错误。
func inconsistencyError(format string, args ...interface{}) error {
	return fmt.Errorf("%w: "+format, append([]interface{}{ErrInconsistent}, args...)...)
}

// shouldRollback 判断错误是否属于应当回滚数据的一致性错误。
func shouldRollback(err error) bool {
	return errors.Is(err, ErrInconsistent)
}
