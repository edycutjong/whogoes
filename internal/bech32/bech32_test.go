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
