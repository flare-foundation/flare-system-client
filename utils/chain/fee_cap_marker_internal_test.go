package chain

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestVersionMarker(t *testing.T) {
	for version, want := range map[string]int64{
		"v1.9.1":           1_09_01_00,
		"v1.10.0":          1_10_00_00,
		"v1.10.0-alpha":    1_10_00_10,
		"v1.10.0-alpha.2":  1_10_00_12,
		"v1.10.0-beta.1":   1_10_00_21,
		"v1.10.0-rc.0":     1_10_00_30,
		"v1.10.0-rc.1+abc": 1_10_00_31,
		"v1.10.0-rc.10":    1_10_00_90,
		"v1.10.0-dev":      1_10_00_90,
		"v1.10.0+build.5":  1_10_00_00,
		"":                 0,
		"1.10.0":           0,
		"v1.100.0":         0,
		"v1.10.0-":         0,
	} {
		require.Equal(t, want, versionMarker(version), version)
	}
}

func TestMarkFeeCap(t *testing.T) {
	previous := feeCapMarker
	feeCapMarker = 1_10_00_31
	t.Cleanup(func() { feeCapMarker = previous })
	require.Equal(t, big.NewInt(6013_491_100_031), MarkFeeCap(big.NewInt(6013_482_911_777)))
	require.Equal(t, big.NewInt(6013_481_100_031), MarkFeeCap(big.NewInt(6013_481_100_031)))
}
