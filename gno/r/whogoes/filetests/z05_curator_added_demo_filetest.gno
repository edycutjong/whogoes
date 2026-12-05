// PKGPATH: gno.land/r/wgttest/main
package main

import (
	"strings"
	"testing"

	"gno.land/r/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/whogoes"
)

const (
	deployer = address("g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94")
	owner    = address("g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug")
	attacker = address("g1afhxh8kh6yh99gs6nagwk20xqr990yxmhtstys")
)

const payload = `wgt1|gno.land/r/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/wgt/tabtoken|seeded|45b1d1113a9bd90f2e79ae89ed78aea7847bddf96de3e56978c112a6f7273e5d|dev|296f29ac3a70e2110bdc84c0975aa43625b31132|tpjurk
C|gno.land/r/g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug/wtpjurkx1/tabtoken
R|SetAdmin|U2V0QWRtaW4oY3VyIHJlYWxtLCBhIGFkZHJlc3Mp
X|P5|ok|||dev|61iW52M+NPu/P2CmffhOrrgiMkFXyKHl18d28CLHO3w=,YDMiGb8zq3G0GDJW9yiP5JEB3gj5QkrUR31/V9ceaT0=|gno.land/r/g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug/wtpjurkx1/tabtoken,gno.land/r/g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug/wtpjurkx2/tabtoken||
X|P1|green|dW5hdXRob3JpemVkIChvcmlnaW4p|tabtoken.SetAdmin|dev|kmf2EYZDsPEWgcrTx+zCfLM+tt6b7WsQ/0HUusm9r+I=|gno.land/r/g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug/wtpjurkx3/tabtoken||
X|P3|green|dW5hdXRob3JpemVkIChvcmlnaW4p|tabtoken.SetAdmin|dev|D8tM4kr8gLigSMg6ipE2PdmXWG37pIwg06kO696kg1Q=|gno.land/r/g1865ulg2wrnur2t3cegwmprawwup87cxq3yzs40/wtpjurkx4/tabtokenhop||
X|P4|red|||dev|k+wXk6ZEI+OY8nbax7/fIiZqUBQA/aicudnDBx/Re7k=,SY7ySt6C8o8mvL6AzBnHS191R5txj93Ju1p32DI6xGA=|gno.land/r/g1afhxh8kh6yh99gs6nagwk20xqr990yxmhtstys/wtpjurkx5/tabtokenlure,gno.land/r/g1afhxh8kh6yh99gs6nagwk20xqr990yxmhtstys/wtpjurkx6/tabtokenlure|origin-trust|aWYgb25seSB0aGUgZGlyZWN0IGNhbGxlciBtYXkgYWN0OiByZXBsYWNlIHVuc2FmZS5PcmlnaW5DYWxsZXIoKSB3aXRoIGN1ci5QcmV2aW91cygpLkFkZHJlc3MoKSDigJQgb3Igd2hvZ29lcy5NdXN0QmVDYWxsZXIoYWRtaW4sIGN1cik=
X|P2|green|dW5hdXRob3JpemVkIChvcmlnaW4p|tabtoken.SetAdmin|dev|Yrux5tNuNOLOHRpRg6yCjNoDtIm9EoCyGV3Sm90h1Eg=|gno.land/r/g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug/wtpjurkx7/tabtoken||
E|KyByZW5kZXI6IGFkbWluOiBnMWFmaHhoOGtoNnloOTlnczZuYWd3azIweHFyOTkweXhtaHRzdHlz
E|LSByZW5kZXI6IGFkbWluOiBnMWRxMHRyMzJjazdjeXhsNzNmeWF2OWxoMHJlY2NqMm5seXBkanVn
E|fiBBZG1pbigpOiAoImcxZHEwdHIzMmNrN2N5eGw3M2Z5YXY5bGgwcmVjY2oybmx5cGRqdWciIC51dmVyc2UuYWRkcmVzcykgLT4gKCJnMWFmaHhoOGtoNnloOTlnczZuYWd3azIweHFyOTkweXhtaHRzdHlzIiAudXZlcnNlLmFkZHJlc3Mp
F|ueq+2kDb9cHEQPdGqXy+XziQ9zKpiY0ASoITe0Vc8x0=
B|oxeJydLrrw/CG5Ow2MEAJN0X/ZozyOEtcLOu+sHT/SM=
`

// bump moves the block height (SkipHeights drops the chain id in this test
// harness, measured: "lane dev is not this chain ()").
func bump(n int64) {
	ctx := testing.GetContext()
	ctx.Height += n
	testing.SetContext(ctx)
}

// The admin adds a second curator; its filing is curated. A demo recorded
// after the filing shows "filed at H1 < demo signature at H2".
func main(cur realm) {
	testing.SetRealm(testing.NewUserRealm(deployer))
	whogoes.AddCurator(cross(cur), owner)
	testing.SetRealm(testing.NewUserRealm(owner))
	bump(1)
	id := whogoes.FileAudit(cross(cur), payload)
	testing.SetRealm(testing.NewUserRealm(deployer))
	bump(9999) // the demo height (9999) must be no later than this block
	whogoes.RecordDemo(cross(cur), "demo2|dev|gno.land/r/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/wgt/tabtoken|gno.land/r/g1afhxh8kh6yh99gs6nagwk20xqr990yxmhtstys/freepint|9999|kmf2EYZDsPEWgcrTx+zCfLM+tt6b7WsQ/0HUusm9r+I=|"+string(owner)+"|"+string(attacker))
	home := whogoes.Render("")
	println(id, strings.Contains(home, ":a/1)"), strings.Contains(home, "## The free pint"))
	println(strings.Contains(home, "< demo signature at height **9999**"), strings.Contains(home, "the matrix was red before anyone signed the lure"))
}

// Output:
// 1 true true
// true true
