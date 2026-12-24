package impl

import (
	"github.com/filecoin-project/lotus/build/buildconstants"
	"gitlab.forceup.in/fil-data-factory/filscan-backend/pkg/chain"
)

// batchFeeRemovedEpoch 是 NV25（Teep / FIP-0100）激活高度：从该高度起，协议不再对
// PreCommitSectorBatch2 / ProveCommitAggregate 等收取批量（聚合）费用。
//
// 聚合器 /aggregators/agg_pre_netfee 与 /aggregators/agg_pro_netfee 至今仍按旧公式估算，
// 会返回链上并不存在的费用（2026-12-24 抽查 1056 条 NV25 之后的消息，无一向 f099 付费），
// 必须在客户端截断，否则会写进 chain.miner_gas_fees 与 pro.miner_funds。
var batchFeeRemovedEpoch = chain.Epoch(buildconstants.UpgradeTeepHeight)

// clampToBatchFeeEra 把 [start, end) 截到仍收取批量费用的高度内；截完为空时 ok=false。
func clampToBatchFeeEra(start, end chain.Epoch) (clamped chain.Epoch, ok bool) {
	if end > batchFeeRemovedEpoch {
		end = batchFeeRemovedEpoch
	}
	return end, start < end
}
