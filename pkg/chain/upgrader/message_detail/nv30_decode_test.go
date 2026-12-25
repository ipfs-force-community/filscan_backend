package message_detail

import (
	"testing"

	"github.com/filecoin-project/go-address"
	verifreg19 "github.com/filecoin-project/go-state-types/builtin/v19/verifreg"
	reward20 "github.com/filecoin-project/go-state-types/builtin/v20/reward"

	"gitlab.forceup.in/fil-data-factory/filscan-backend/pkg/chain"
)

// NV30(Ponderosa) 高度落到 actors v20。
func TestActorsVersionFromEpochNV30(t *testing.T) {
	av, err := ActorsVersionFromEpoch(chain.Epoch(UpgradePonderosaHeight.Int64()))
	if err != nil {
		t.Fatalf("ActorsVersionFromEpoch: %v", err)
	}
	if av != 20 {
		t.Errorf("actors version = %d, want 20", av)
	}

	av, err = ActorsVersionFromEpoch(chain.Epoch(UpgradePonderosaHeight.Int64() - 1))
	if err != nil {
		t.Fatalf("ActorsVersionFromEpoch: %v", err)
	}
	if av != 19 {
		t.Errorf("升级前一个高度 actors version = %d, want 19", av)
	}
}

// NV30 高度的消息走 v20 解码器，NV29 引入的奖励流方法照常能解。
func TestDecodeNV30UsesV20Decoder(t *testing.T) {
	params := &reward20.ClaimParams{
		ID:      reward20.StreamID(caliServiceStreamID),
		Wallets: []address.Address{mustAddr(t, "f0199897")},
	}

	res, err := DecodeParamsFromVersion(chain.Epoch(UpgradePonderosaHeight.Int64()), cborParams(t, params), "ClaimExported")
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if res == nil {
		t.Fatal("NV30 高度的 ClaimExported 参数应能解码，得到 nil")
	}
}

// FIP-0122 删除了 Fil+ actor：v20 不再认 verifreg/datacap 的方法，保持未知方法的
// (nil,nil) 降级行为；同一方法在 NV29 高度仍按 v19 解码，历史消息展示不受影响。
func TestDecodeNV30DropsFilPlusMethods(t *testing.T) {
	client := mustAddr(t, "f0199897")
	raw := cborParams(t, &verifreg19.AddVerifiedClientParams{Address: client, Allowance: verifreg19.DataCap{Int: verifreg19.MinVerifiedDealSize.Int}})

	res, err := DecodeParamsFromVersion(chain.Epoch(UpgradePonderosaHeight.Int64()), raw, "AddVerifiedClient")
	if err != nil || res != nil {
		t.Fatalf("NV30 高度的 AddVerifiedClient 应 (nil,nil)，得到 res=%v err=%v", res, err)
	}

	res, err = DecodeParamsFromVersion(chain.Epoch(UpgradeSolsticeHeight.Int64()), raw, "AddVerifiedClient")
	if err != nil || res == nil {
		t.Fatalf("NV29 高度的 AddVerifiedClient 应能解码，得到 res=%v err=%v", res, err)
	}
}
