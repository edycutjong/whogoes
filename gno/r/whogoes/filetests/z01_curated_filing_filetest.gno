// PKGPATH: gno.land/r/wgttest/main
package main

import (
	"encoding/base64"
	"strings"
	"testing"

	"gno.land/r/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/whogoes"
)

const deployer = address("g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94")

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

// svgs decodes every inline SVG image a Render page carries.
func svgs(page string) []string {
	var out []string
	for _, part := range strings.Split(page, "data:image/svg+xml;base64,")[1:] {
		b, err := base64.StdEncoding.DecodeString(part[:strings.Index(part, ")")])
		if err != nil {
			panic(err)
		}
		out = append(out, string(b))
	}
	return out
}

func main(cur realm) {
	testing.SetRealm(testing.NewUserRealm(deployer))
	id := whogoes.FileAudit(cross(cur), payload)
	println(id, whogoes.Count(), whogoes.Latest("gno.land/r/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/wgt/tabtoken"))
	println(whogoes.CellState(id, "SetAdmin", "P4"), whogoes.CellState(id, "SetAdmin", "P1"))
	page := whogoes.Render("a/1")
	println(strings.Contains(page, "(curator)"), strings.Contains(page, "LET IN ×2"), strings.Contains(page, "not reproduced by the curator"))
	stamps := 0
	for _, s := range svgs(page) {
		stamps += strings.Count(s, "<use href=")
	}
	println("stamps on a/1:", stamps)
	home := whogoes.Render("")
	println(strings.Contains(home, "The gate let this one in"), strings.Contains(home, ":a/1)"))
	row := whogoes.Render("a/1/f/SetAdmin")
	println(strings.Contains(row, "owner signs lure.SetAdmin"), strings.Contains(row, "D_owner"))
}

// Output:
// 1 1 1
// red green
// true true false
// stamps on a/1: 4
// true true
// true true
