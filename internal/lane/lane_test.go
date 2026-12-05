package lane

import "testing"

func TestOwned(t *testing.T) {
	yes := []string{
		"gno.land/r/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/wgt/tabtoken",
		"gno.land/r/g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug/w1x1/tabtoken",
		"gno.land/p/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/whogoes",
	}
	no := []string{
		"gno.land/r/gnops/valopers",
		"gno.land/r/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94", // the namespace root is not a package of ours
		"gno.land/r/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94x/evil",
		"gno.land/r/evil/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/wgt",
		"gno.land/x/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/wgt",
	}
	for _, p := range yes {
		if !Owned(p) {
			t.Errorf("%s: want owned", p)
		}
	}
	for _, p := range no {
		if Owned(p) {
			t.Errorf("%s: want not owned", p)
		}
	}
}

func TestFee(t *testing.T) {
	if got := Onyx.Fee(30_000_000); got != "30000ugnot" {
		t.Fatal(got)
	}
}

func TestFeeRoundsUp(t *testing.T) {
	for gas, want := range map[int64]string{2_716_045: "2717ugnot", 3_000_000: "3000ugnot", 1: "1ugnot", 30_000_000: "30000ugnot"} {
		if got := Onyx.Fee(gas); got != want {
			t.Errorf("Fee(%d) = %s, want %s", gas, got, want)
		}
	}
}
