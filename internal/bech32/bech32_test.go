package bech32

import "testing"

func TestKnownAddresses(t *testing.T) {
	for _, a := range []string{
		"g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94",
		"g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug",
		"g1afhxh8kh6yh99gs6nagwk20xqr990yxmhtstys",
	} {
		if !IsAddress(a) {
			t.Errorf("%s: want address", a)
		}
		_, p, _ := Decode(a)
		b, err := Encode("g", p)
		if err != nil || b != a {
			t.Errorf("round trip %s -> %s (%v)", a, b, err)
		}
	}
}

func TestRejects(t *testing.T) {
	for _, s := range []string{
		"g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u95", // checksum flipped
		"G1UC47A3GFYLQC5KPHYS0TPHA9NJQPF9936A5U94", // upper case is not how gno writes them
		"g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94x",
		"welcome", "", "g1", "gno.land/r/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/wgt",
	} {
		if IsAddress(s) {
			t.Errorf("%q: want not an address", s)
		}
	}
}

// The hop realm's address as the chain reported it in the P0a precheck
// (evidence/precheck/gnodev/results.tsv, p3-stranger-hop-whoami, h19).
func TestRealmAddress(t *testing.T) {
	got := RealmAddress("gno.land/r/g1865ulg2wrnur2t3cegwmprawwup87cxq3yzs40/wgtpre/hop")
	if want := "g10er5jxuu9q94me20lyze80qx9t75qxeqmaqpc0"; got != want {
		t.Fatalf("RealmAddress = %s, want %s", got, want)
	}
	if got := RealmAddress("gno.land/e/g1rjamajw93zr586037wzujj9ckqaluf4rlvpvkv/run"); got != "g1rjamajw93zr586037wzujj9ckqaluf4rlvpvkv" {
		t.Fatalf("run path = %s", got)
	}
}
