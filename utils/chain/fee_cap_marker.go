package chain

import (
	"fmt"
	"math/big"
	"os"
	"regexp"
	"strconv"
)

// feeCapMarker is the FSD release from FSD_VERSION, written into the last 7 wei digits of
// every type 2 fee cap so the chain shows which FSD release a provider runs. The digits are
// M mm pp t n: major, minor, patch, then the pre-release label t (0 final, 1 alpha,
// 2 beta, 3 rc, 9 any other) and its number n. It is 0 when FSD_VERSION is unset or does not fit,
// and then fee caps are left unchanged.
var feeCapMarker = versionMarker(os.Getenv("FSD_VERSION"))

var (
	semverRe     = regexp.MustCompile(`^v[1-9]\.\d{1,2}\.\d{1,2}(?:-([0-9A-Za-z.-]+))?(?:\+[0-9A-Za-z.-]+)?$`)
	preReleaseRe = regexp.MustCompile(`^(alpha|beta|rc)(?:\.(\d))?$`)
	preLabels    = map[string]int64{"alpha": 10, "beta": 20, "rc": 30}
)

func versionMarker(version string) int64 {
	m := semverRe.FindStringSubmatch(version)
	if m == nil {
		return 0
	}
	var major, minor, patch, pre int64
	_, _ = fmt.Sscanf(version, "v%d.%d.%d", &major, &minor, &patch)
	if m[1] != "" {
		pre = 90
		if p := preReleaseRe.FindStringSubmatch(m[1]); p != nil {
			n, _ := strconv.ParseInt(p[2], 10, 64)
			pre = preLabels[p[1]] + n
		}
	}
	return major*1_000_000 + minor*10_000 + patch*100 + pre
}

// MarkFeeCap raises feeCap by less than 10^7 wei so its last 7 digits are the marker.
// Raising never takes the fee cap below the tip, and the fee cap does not bind in practice.
func MarkFeeCap(feeCap *big.Int) *big.Int {
	if feeCapMarker == 0 {
		return feeCap
	}
	modulus := big.NewInt(10_000_000)
	raise := new(big.Int).Sub(big.NewInt(feeCapMarker), new(big.Int).Mod(feeCap, modulus))
	raise.Mod(raise, modulus)
	return raise.Add(raise, feeCap)
}
