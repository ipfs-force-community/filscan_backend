package impl

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-resty/resty/v2"
	"github.com/stretchr/testify/require"
	"gitlab.forceup.in/fil-data-factory/filscan-backend/pkg/chain"
)

// NV25（FIP-0100）起批量费用已取消：不得再向聚合器取数，跨界区间只取激活高度之前的部分。
func TestAggNetFeeStopsAtNV25(t *testing.T) {
	type call struct {
		Path       string
		Start, End int64
	}
	var calls []call
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c := call{Path: r.URL.Path}
		_ = json.NewDecoder(r.Body).Decode(&c)
		calls = append(calls, c)
		_, _ = w.Write([]byte(`{"code":0,"data":[{"Miner":"0100","AggFee":"7"}]}`))
	}))
	defer srv.Close()

	agg := NewLondobellAggImpl(srv.URL, resty.New())
	n := batchFeeRemovedEpoch

	for _, c := range []struct {
		name       string
		start, end chain.Epoch
		wantEnd    chain.Epoch
		want       int
	}{
		{"激活前最后一个高度", n - 1, n, n, 1},
		{"激活高度", n, n + 1, 0, 0},
		{"激活后", n + 100, n + 220, 0, 0},
		{"跨界截断", n - 60, n + 60, n, 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			calls = nil
			pre, err := agg.AggPreNetFee(context.Background(), c.start, c.end)
			require.NoError(t, err)
			require.Len(t, pre, c.want)
			pro, err := agg.AggProNetFee(context.Background(), c.start, c.end)
			require.NoError(t, err)
			require.Len(t, pro, c.want)
			require.Len(t, calls, 2*c.want)
			for _, got := range calls {
				require.Equal(t, c.start.Int64(), got.Start)
				require.Equal(t, c.wantEnd.Int64(), got.End)
			}
		})
	}
}
