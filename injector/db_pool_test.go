package injector

import (
	"testing"

	"github.com/stretchr/testify/require"
	"gitlab.forceup.in/fil-data-factory/filscan-backend/modules/common/config"
)

func TestResolveMaxOpenConns(t *testing.T) {
	positive := 17
	zero := 0
	negative := -3

	tests := []struct {
		name string
		conf *config.Config
		want int
	}{
		{"nil config falls back", nil, DefaultMaxOpenConns},
		{"missing field falls back", &config.Config{}, DefaultMaxOpenConns},
		{"zero falls back", &config.Config{DBMaxOpenConns: &zero}, DefaultMaxOpenConns},
		{"negative falls back", &config.Config{DBMaxOpenConns: &negative}, DefaultMaxOpenConns},
		{"explicit positive wins", &config.Config{DBMaxOpenConns: &positive}, 17},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, resolveMaxOpenConns(tt.conf))
			require.Greater(t, resolveMaxOpenConns(tt.conf), 0,
				"database/sql treats 0 as unlimited, which is exactly the failure mode we are fixing")
		})
	}
}
