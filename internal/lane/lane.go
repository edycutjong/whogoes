// Package lane names the two networks Who Goes There runs on and the six
// testnet keys it signs with. The local lane is gnodev built from the Onyx
// commit; the Onyx lane is the judged evidence. Hashes are always tagged with
// their lane and never mixed.
package lane

import (
	"fmt"
	"strings"
)

type Lane struct {
	Name    string // "local" or "onyx"
	Remote  string
	ChainID string
	// GasFeeUgnotPer1000Gas is the gas price both lanes are run at (Onyx's).
	GasFeeUgnotPer1000Gas int64
}

var (
	Local = Lane{Name: "local", Remote: "http://127.0.0.1:36657", ChainID: "dev", GasFeeUgnotPer1000Gas: 1}
	Onyx  = Lane{Name: "onyx", Remote: "https://rpc.onyx.testnets.gno.land:443", ChainID: "onyx-1", GasFeeUgnotPer1000Gas: 1}
	// Mirror is a second local gnodev (same commit, port 46657) that stands in
	// for Onyx when testing the remote-lane path (planner, local typecheck
	// first, lane check) without spending GNOT. Its evidence says "mirror".
	Mirror = Lane{Name: "mirror", Remote: "http://127.0.0.1:46657", ChainID: "dev", GasFeeUgnotPer1000Gas: 1}
)

func ByName(name string) (Lane, error) {
	switch name {
	case "local":
		return Local, nil
	case "onyx":
		return Onyx, nil
	case "mirror":
		return Mirror, nil
	}
	return Lane{}, fmt.Errorf("unknown lane %q (local|onyx|mirror)", name)
}

// Fee returns the -gas-fee value for a gas-wanted amount at the lane's price.
func (l Lane) Fee(gasWanted int64) string {
	// round up: the chain rejects a fee below gas × price ("insufficient fee
	// error", measured with gas-wanted 2,716,045 and fee 2716ugnot)
	fee := (gasWanted*l.GasFeeUgnotPer1000Gas + 999) / 1000
	if fee < 1 {
		fee = 1
	}
	return fmt.Sprintf("%dugnot", fee)
}

// Key is one of the six testnet keys under ~/.config/gno/trespass.
type Key struct{ Name, Address string }

var (
	Deployer = Key{"wgt-deployer", "g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94"}
	Owner    = Key{"wgt-owner", "g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug"}
	Stranger = Key{"wgt-stranger", "g1lgzh4yj7xm32vr92ptq9uzmg9etnev3uxrwmrd"}
	Runner   = Key{"wgt-runner", "g1rjamajw93zr586037wzujj9ckqaluf4rlvpvkv"}
	Hopper   = Key{"wgt-hopper", "g1865ulg2wrnur2t3cegwmprawwup87cxq3yzs40"}
	Attacker = Key{"wgt-attacker", "g1afhxh8kh6yh99gs6nagwk20xqr990yxmhtstys"}
	All      = []Key{Deployer, Owner, Stranger, Runner, Hopper, Attacker}
)

// Owned reports whether pkgpath lives under one of our six keys' namespaces.
// Only owned paths ever receive a transaction (spec: "only clones are attacked").
func Owned(pkgpath string) bool {
	for _, k := range All {
		for _, kind := range []string{"r", "p"} {
			prefix := "gno.land/" + kind + "/" + k.Address + "/"
			if strings.HasPrefix(pkgpath, prefix) && len(pkgpath) > len(prefix) {
				return true
			}
		}
	}
	return false
}
