package dal

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// 这两条测试钉住 2026-11-28 锁爆炸事故的修复：
// 任何 interval 分支都必须带 epoch 条件，否则 PG 会在计划期锁住全部 318 个分区。
func TestMinerLuckyQueryAlwaysConstrainsEpoch(t *testing.T) {
	const epoch int64 = 6585000
	for _, it := range []string{"24h", "7d", "30d", "1y"} {
		t.Run(it, func(t *testing.T) {
			sql, err := minerLuckySQL(it)
			require.NoError(t, err)
			require.Contains(t, sql, "b.epoch", "每个分支都必须有 epoch 谓词以便分区剪枝")

			params := minerLuckyParams(it, "f01002224", epoch)
			require.Len(t, params, 3, "SQL 有 3 个占位符，参数必须一一对应")
			require.Equal(t, "f01002224", params[0])
			require.Equal(t, it, params[1])

			if it == "1y" {
				require.True(t, strings.Contains(sql, "b.epoch >= ?"), "1y 用一年下界")
				require.Equal(t, epoch-2880*365, params[2])
			} else {
				require.True(t, strings.Contains(sql, "b.epoch = ?"), "其余 interval 用精确 epoch")
				require.Equal(t, epoch, params[2])
			}
		})
	}
}
