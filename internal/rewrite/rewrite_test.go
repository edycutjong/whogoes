package rewrite

import (
	"strings"
	"testing"

	"github.com/edycutjong/whogoes/internal/bech32"
	"github.com/edycutjong/whogoes/internal/fetch"
)

const (
	dep   = "g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94"
	owner = "g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug"
	other = "g1afhxh8kh6yh99gs6nagwk20xqr990yxmhtstys"
	base  = "gno.land/r/" + owner + "/w1x1"
)

func pkg(src string) map[string]string {
	return map[string]string{"gnomod.toml": "module = \"gno.land/r/someone/thing\"\ngno = \"0.9\"\n", "x.gno": src}
}

func TestSingleLiteral(t *testing.T) {
	src := `package thing

import "gno.land/r/` + dep + `/wgt/tabtoken"

var admin = address("` + dep + `")
var note = "paid by ` + dep + `"
var bad = address("g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u95")

func Ping() { _ = tabtoken.Admin }
`
	r, err := Clone(pkg(src), base, owner, "")
	if err != nil || r.Ambiguous {
		t.Fatal(err, r.Ambiguous)
	}
	got := r.Files["x.gno"]
	if !strings.Contains(got, `address("`+owner+`")`) {
		t.Error("admin literal not rewritten")
	}
	if !strings.Contains(got, `import "gno.land/r/`+dep+`/wgt/tabtoken"`) {
		t.Error("import path touched")
	}
	if !strings.Contains(got, `"paid by `+dep+`"`) {
		t.Error("longer string touched")
	}
	if !strings.Contains(got, "a5u95") {
		t.Error("checksum-invalid literal touched")
	}
	if r.NewModule != base+"/thing" || !strings.Contains(r.Files["gnomod.toml"], `module = "`+base+`/thing"`) {
		t.Errorf("module: %s", r.Files["gnomod.toml"])
	}
	if len(r.Edits) != 2 {
		t.Fatalf("edits: %+v", r.Edits)
	}
	if e := r.Edits[1]; e.File != "x.gno" || e.Line != 5 || e.From != dep || e.To != owner {
		t.Errorf("edit: %+v", e)
	}
	d := Diff(r, "a", "b")
	if !strings.Contains(d, "-var admin = address(\""+dep+"\")") || !strings.Contains(d, "+var admin = address(\""+owner+"\")") {
		t.Error(d)
	}
}

func TestTwoLiteralsAdminVar(t *testing.T) {
	src := `package thing

const treasury = address("` + other + `")

var (
	Owner = address("` + dep + `")
	x     = address("` + other + `")
)
`
	r, err := Clone(pkg(src), base, owner, "")
	if err != nil || r.Ambiguous {
		t.Fatal(err, r.Ambiguous)
	}
	if r.AdminLiteral != dep {
		t.Fatalf("admin literal %s", r.AdminLiteral)
	}
	by := Bystander(other)
	if !bech32.IsAddress(by) || by == other || by == owner {
		t.Fatalf("bystander %s", by)
	}
	if strings.Count(r.Files["x.gno"], by) != 2 || !strings.Contains(r.Files["x.gno"], owner) {
		t.Error(r.Files["x.gno"])
	}
	if Bystander(other) != by {
		t.Error("bystander not deterministic")
	}
}

func TestAmbiguous(t *testing.T) {
	src := `package thing

var a = address("` + dep + `")
var b = address("` + other + `")
`
	r, err := Clone(pkg(src), base, owner, "")
	if err != nil || !r.Ambiguous {
		t.Fatal("want ambiguous")
	}
	r, err = Clone(pkg(src), base, owner, other)
	if err != nil || r.Ambiguous || r.AdminLiteral != other {
		t.Fatalf("flag: %v %+v", err, r)
	}
	if !strings.Contains(r.Files["x.gno"], `var b = address("`+owner+`")`) {
		t.Error(r.Files["x.gno"])
	}
}

func TestSamples(t *testing.T) {
	cases := map[string]struct {
		literal  string
		changed  bool
		importsK string
	}{
		"tabtoken":     {owner, false, ""},
		"strongbox":    {dep, true, ""},
		"noticeboard":  {"", false, ""},
		"taproom":      {dep, true, ""}, // v1.0.3: the guard is inlined, no p/whogoes import
		"ledgerbridge": {dep, true, "gno.land/r/" + dep + "/wgt/tabtoken"},
	}
	for name, c := range cases {
		files, err := fetch.ReadDir("../../samples/" + name)
		if err != nil {
			t.Fatal(err)
		}
		r, err := Clone(files, base, owner, "")
		if err != nil || r.Ambiguous {
			t.Fatalf("%s: %v ambiguous=%v", name, err, r.Ambiguous)
		}
		if r.AdminLiteral != c.literal {
			t.Errorf("%s: admin literal %q want %q", name, r.AdminLiteral, c.literal)
		}
		src := r.Files[name+".gno"]
		if c.changed && (strings.Contains(strings.ReplaceAll(src, `"`+c.importsK+`"`, ""), `"`+dep+`"`) || !strings.Contains(src, owner)) {
			t.Errorf("%s: deployer literal left or owner missing", name)
		}
		if c.importsK != "" && !strings.Contains(src, `"`+c.importsK+`"`) {
			t.Errorf("%s: import rewritten", name)
		}
		if r.NewModule != base+"/"+name {
			t.Errorf("%s: module %s", name, r.NewModule)
		}
	}
}

func TestStripsChainAddpkgTable(t *testing.T) {
	files := map[string]string{
		"gnomod.toml": "module = \"gno.land/r/" + dep + "/wgt/x\"\ngno = \"0.9\"\n\n[addpkg]\n  creator = \"" + dep + "\"\n  height = 9\n",
		"x.gno":       "package x\n",
	}
	r, err := Clone(files, base, owner, "")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(r.Files["gnomod.toml"], "addpkg") || strings.Contains(r.Files["gnomod.toml"], "height") {
		t.Errorf("gnomod: %q", r.Files["gnomod.toml"])
	}
	if r.OriginalCreator != dep {
		t.Errorf("creator %q", r.OriginalCreator)
	}
	if !strings.Contains(Diff(r, "a", "b"), "-[addpkg]") {
		t.Error(Diff(r, "a", "b"))
	}
}
