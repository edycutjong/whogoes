package probe

import (
	"os"
	"strings"
	"testing"

	"github.com/edycutjong/whogoes/internal/analyze"
	"github.com/edycutjong/whogoes/internal/lane"
)

func TestArgPolicy(t *testing.T) {
	f := analyze.Func{Name: "Mint", Params: []analyze.Param{{Name: "cur", Type: "realm"}, {Name: "to", Type: "address"}, {Name: "n", Type: "int64"}, {Name: "s", Type: "string"}, {Name: "b", Type: "bool"}, {Name: "u", Type: "uint8"}}}
	args, _, ok := Args(f, true)
	if !ok || len(args) != 5 {
		t.Fatalf("args %v ok=%v", args, ok)
	}
	if args[0].CLI != lane.Attacker.Address || args[1].CLI != "1" || args[2].CLI != "wgt" || args[3].CLI != "true" || args[4].Expr != "1" {
		t.Fatalf("policy: %+v", args)
	}
	if _, bad, ok := Args(analyze.Func{Params: []analyze.Param{{Name: "cur", Type: "realm"}, {Name: "m", Type: "map[string]int"}}}, true); ok || bad != "map[string]int" {
		t.Fatalf("map param must be arg-type, got ok=%v bad=%q", ok, bad)
	}
}

func TestHelperAndRunScript(t *testing.T) {
	clone := "gno.land/r/g1x/w1x2/tabtoken"
	args, _, _ := Args(analyze.Func{Params: []analyze.Param{{Name: "cur", Type: "realm"}, {Name: "a", Type: "address"}}}, true)
	files := Helper("lure", "gno.land/r/g1y/w1x2/tabtokenlure", clone, []Call{{Func: "SetAdmin", Crossing: true, Args: args}, {Func: "SetNotice", Args: []Arg{{Type: "string", Expr: `"wgt"`}}}})
	src := files["tabtokenlure.gno"]
	for _, want := range []string{"package tabtokenlure", `import target "` + clone + `"`,
		"func SetAdmin(cur realm) {\n\ttarget.SetAdmin(cross(cur), address(\"" + lane.Attacker.Address + "\"))",
		"func SetNotice(cur realm) {\n\ttarget.SetNotice(\"wgt\")"} {
		if !strings.Contains(src, want) {
			t.Errorf("lure missing %q:\n%s", want, src)
		}
	}
	if !strings.Contains(files["gnomod.toml"], `module = "gno.land/r/g1y/w1x2/tabtokenlure"`) {
		t.Errorf("gnomod: %s", files["gnomod.toml"])
	}
	run := RunScript(clone, Call{Func: "SetAdmin", Crossing: true, Args: args})
	if !strings.Contains(run, "func main(cur realm) {\n\ttarget.SetAdmin(cross(cur), address(") {
		t.Errorf("run script:\n%s", run)
	}
}

func read(t *testing.T, p string) map[string]string {
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return map[string]string{"x.gno": string(b)}
}

func TestFixOriginTrust(t *testing.T) {
	files := read(t, "../../samples/tabtoken/tabtoken.gno")
	out, desc, err := Fix(files, "SetAdmin", "origin-trust", "g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug", "gno.land/p/g1z/whogoes")
	if err != nil {
		t.Fatal(err)
	}
	s := out["x.gno"]
	if strings.Contains(s, "OriginCaller") || strings.Contains(s, `"chain/runtime/unsafe"`) || !strings.Contains(s, "if cur.Previous().Address() != admin {") {
		t.Fatalf("origin fix not applied (%s):\n%s", desc, s)
	}
	if _, _, err := analyze.Parse(out); err != nil {
		t.Fatalf("fixed source does not parse: %v", err)
	}
}

func TestFixRealmTrust(t *testing.T) {
	files := read(t, "../../samples/taproom/taproom.gno")
	// the clone rewriter turns the admin literal into the owner's address
	owner := "g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug"
	files["x.gno"] = strings.Replace(files["x.gno"], `address("g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94")`, `address("`+owner+`")`, 1)
	out, _, err := Fix(files, "SetBarkeep", "realm-trust", owner, "gno.land/p/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/whogoes")
	if err != nil {
		t.Fatal(err)
	}
	s := out["x.gno"]
	if !strings.Contains(s, "func SetBarkeep(cur realm, a address) {\n\twhogoes.MustBeCaller(admin, cur)") {
		t.Fatalf("guard not first statement:\n%s", s)
	}
	if strings.Count(s, `"gno.land/p/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/whogoes"`) != 1 {
		t.Fatalf("guard import duplicated or missing")
	}
	// a file without the guard import gets one
	tb := read(t, "../../samples/tabtoken/tabtoken.gno")
	out2, _, err := Fix(tb, "Mint", "realm-trust", owner, "gno.land/p/g1z/whogoes")
	if err != nil || !strings.Contains(out2["x.gno"], "import \"gno.land/p/g1z/whogoes\"") {
		t.Fatalf("import not added: %v\n%s", err, out2["x.gno"])
	}
	if _, _, err := analyze.Parse(out2); err != nil {
		t.Fatalf("parse: %v", err)
	}
}

func TestFixOriginTrustAliased(t *testing.T) {
	files := read(t, "../../samples/tabtoken/tabtoken.gno")
	files["x.gno"] = strings.Replace(strings.Replace(files["x.gno"], `"chain/runtime/unsafe"`, `rt "chain/runtime/unsafe"`, 1), "unsafe.OriginCaller()", "rt.OriginCaller()", 1)
	out, _, err := Fix(files, "SetAdmin", "origin-trust", "g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug", "gno.land/p/g1z/whogoes")
	if err != nil {
		t.Fatal(err)
	}
	if s := out["x.gno"]; strings.Contains(s, "OriginCaller") || strings.Contains(s, "chain/runtime/unsafe") {
		t.Fatalf("aliased origin fix not applied:\n%s", s)
	}
}

// "sort." must not count as a use of the alias "rt" (QA r2 M7).
func TestFixAliasNotFooledBySubstring(t *testing.T) {
	src := "package x\n\nimport (\n\trt \"chain/runtime/unsafe\"\n\t\"sort\"\n)\n\nvar admin = address(\"g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug\")\n\nfunc S(cur realm, a address) {\n\tif rt.OriginCaller() != admin {\n\t\tpanic(\"no\")\n\t}\n\tsort.Strings(nil)\n}\n"
	out, _, err := Fix(map[string]string{"x.gno": src}, "S", "origin-trust", "g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug", "gno.land/p/g1z/whogoes")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out["x.gno"], "chain/runtime/unsafe") || !strings.Contains(out["x.gno"], "\"sort\"") {
		t.Fatalf("import handling wrong:\n%s", out["x.gno"])
	}
}

// The admin variable is chosen deterministically (a2a r04): several package
// variables initialised from the owner's address → the one whose name reads
// as the admin; several such names (or none among several) → no automatic fix.
func TestFixRealmTrustPicksAdminDeterministically(t *testing.T) {
	owner := "g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug"
	src := func(vars string) map[string]string {
		return map[string]string{"gnomod.toml": "module = \"gno.land/r/x/y\"\n", "a.gno": "package y\n\n" + vars +
			"\nfunc Set(cur realm, a address) { _ = a }\n"}
	}
	two := `var feeSink = address("` + owner + `")` + "\n" + `var admin = address("` + owner + `")` + "\n"
	for i := 0; i < 20; i++ {
		out, _, err := Fix(src(two), "Set", "realm-trust", owner, "gno.land/p/z/whogoes")
		if err != nil || !strings.Contains(out["a.gno"], "whogoes.MustBeCaller(admin, cur)") {
			t.Fatalf("want the admin-named var, got %v\n%s", err, out["a.gno"])
		}
	}
	amb := `var admin = address("` + owner + `")` + "\n" + `var owner2 = address("` + owner + `")` + "\n"
	if _, _, err := Fix(src(amb), "Set", "realm-trust", owner, "gno.land/p/z/whogoes"); err == nil || !strings.Contains(err.Error(), "no automatic fix") {
		t.Fatalf("two admin-named vars must refuse, got %v", err)
	}
	none := `var feeSink = address("` + owner + `")` + "\n" + `var treasury = address("` + owner + `")` + "\n"
	if _, _, err := Fix(src(none), "Set", "realm-trust", owner, "gno.land/p/z/whogoes"); err == nil {
		t.Fatal("two unnamed candidates must refuse")
	}
}

// Candidates across two files, and a lone unnamed candidate (a2a r04 QA):
// the admin-named var wins from any file; a fee sink alone gets no fix.
func TestFixRealmTrustAcrossFilesAndLoneSink(t *testing.T) {
	owner := "g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug"
	files := map[string]string{"gnomod.toml": "module = \"gno.land/r/x/y\"\n",
		"a.gno": "package y\n\nvar feeSink = address(\"" + owner + "\")\n\nfunc Set(cur realm, a address) { _ = a }\n",
		"b.gno": "package y\n\nvar keeper = address(\"" + owner + "\")\n"}
	for i := 0; i < 20; i++ {
		out, _, err := Fix(files, "Set", "realm-trust", owner, "gno.land/p/z/whogoes")
		if err != nil || !strings.Contains(out["a.gno"], "whogoes.MustBeCaller(keeper, cur)") {
			t.Fatalf("want keeper from b.gno: %v", err)
		}
	}
	lone := map[string]string{"gnomod.toml": files["gnomod.toml"],
		"a.gno": "package y\n\nvar feeSink = address(\"" + owner + "\")\n\nfunc Set(cur realm, a address) { _ = a }\n"}
	if _, _, err := Fix(lone, "Set", "realm-trust", owner, "gno.land/p/z/whogoes"); err == nil {
		t.Fatal("a lone fee sink must not be bound as the admin")
	}
}

// Inline mode (guardPath ""), what wgt audit uses since v1.0.3: Onyx's package
// approver left p/whogoes inert (we infer: p/ packages that take a realm value), so a fixed clone that
// imported p/whogoes would never go live there.
func TestFixRealmTrustInline(t *testing.T) {
	owner := "g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug"
	tb := read(t, "../../samples/tabtoken/tabtoken.gno")
	out, desc, err := Fix(tb, "Mint", "realm-trust", owner, "")
	if err != nil {
		t.Fatal(err)
	}
	s := out["x.gno"]
	if strings.Contains(s, "/whogoes\"") {
		t.Fatalf("inline mode imported the guard package:\n%s", s)
	}
	if strings.Count(s, "func "+InlineGuardName+"(") != 1 || !strings.Contains(s, InlineGuardName+"(") {
		t.Fatalf("inline guard missing or duplicated:\n%s", s)
	}
	for _, lit := range []string{`"whogoes: refused: stale realm value"`, `"whogoes: refused: not the caller"`} {
		if !strings.Contains(s, lit) {
			t.Fatalf("inline guard lost the package's panic text %s", lit)
		}
	}
	if !strings.Contains(desc, "inlined") {
		t.Fatalf("description does not say the guard was inlined: %q", desc)
	}
	if _, _, err := analyze.Parse(out); err != nil {
		t.Fatalf("parse: %v", err)
	}
	// applying the fix again (a second function) adds no second helper
	out2, _, err := Fix(out, "Mint", "realm-trust", owner, "")
	if err != nil || strings.Count(out2["x.gno"], "func "+InlineGuardName+"(") != 1 {
		t.Fatalf("second inline fix duplicated the helper: %v", err)
	}
}

// a2a r07: a crossing function that never reads its realm value declares it
// "_" (the idiomatic shape of an OriginCaller check); the fix must name it
// before reading it, or the fixed clone does not compile and the fix is never
// verified.
func TestFixUnderscoreRealmParam(t *testing.T) {
	owner := "g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug"
	src := map[string]string{"x.gno": `package tok

import "chain/runtime/unsafe"

var admin = address("` + owner + `")

var fee int64

func SetAdmin(_ realm, a address) {
	if unsafe.OriginCaller() != admin {
		panic("unauthorized (origin)")
	}
	admin = a
}

func SetFee(_ realm, n int64) {
	cur := n
	fee = cur
}
`}
	out, desc, err := Fix(src, "SetAdmin", "origin-trust", owner, "")
	if err != nil {
		t.Fatal(err)
	}
	s := out["x.gno"]
	if !strings.Contains(s, "func SetAdmin(cur realm, a address) {") || !strings.Contains(s, "if cur.Previous().Address() != admin {") ||
		strings.Contains(s, "_.Previous()") || strings.Contains(s, `"chain/runtime/unsafe"`) || !strings.Contains(desc, "named cur") {
		t.Fatalf("origin fix on a _ realm parameter (%s):\n%s", desc, s)
	}
	if !strings.Contains(s, "func SetFee(_ realm, n int64) {") {
		t.Fatalf("the fix renamed another function's parameter:\n%s", s)
	}
	if _, _, err := analyze.Parse(out); err != nil {
		t.Fatalf("fixed source does not parse: %v", err)
	}
	// realm-trust on a _ parameter: named cur, the inline guard reads it
	out, desc, err = Fix(map[string]string{"x.gno": strings.Replace(src["x.gno"], "\tcur := n\n\tfee = cur\n", "\tfee = n\n", 1)}, "SetFee", "realm-trust", owner, "")
	if err != nil {
		t.Fatal(err)
	}
	s = out["x.gno"]
	if !strings.Contains(s, "func SetFee(cur realm, n int64) {") || !strings.Contains(s, InlineGuardName+"(admin, cur)") || !strings.Contains(desc, "named cur") {
		t.Fatalf("realm-trust fix on a _ realm parameter (%s):\n%s", desc, s)
	}
	if _, _, err := analyze.Parse(out); err != nil {
		t.Fatalf("fixed source does not parse: %v", err)
	}
	// SetFee uses the name cur for a local: Gno accepts no other name for the
	// realm parameter, so there is no automatic fix (never a clone that cannot compile)
	if _, _, err := Fix(src, "SetFee", "realm-trust", owner, ""); err == nil || !strings.Contains(err.Error(), "uses the name cur") {
		t.Fatalf("want a refusal when cur is taken, got %v", err)
	}
}

// The guard binds the variable the function's own caller check compares, not
// a name that merely contains "owner"; with no comparison, only a lone var
// whose whole name is an admin name is bound; a value that only contains the
// owner's address (a struct, a slice) is never a candidate (a2a r07).
func TestFixRealmTrustBindsWhatTheCheckCompares(t *testing.T) {
	owner := "g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug"
	src := func(vars, body string) map[string]string {
		return map[string]string{"gnomod.toml": "module = \"gno.land/r/x/y\"\n", "a.gno": "package y\n\n" + vars +
			"\nfunc Set(cur realm, a address) {\n" + body + "\t_ = a\n}\n"}
	}
	vars := `var boss = address("` + owner + `")` + "\n" + `var ownerWallet = address("` + owner + `")` + "\n"
	check := "\tp := cur.Previous()\n\tif p.IsUserCall() && p.Address() != boss {\n\t\tpanic(\"no\")\n\t}\n"
	out, _, err := Fix(src(vars, check), "Set", "realm-trust", owner, "")
	if err != nil || !strings.Contains(out["a.gno"], InlineGuardName+"(boss, cur)") {
		t.Fatalf("want the compared var boss: %v\n%s", err, out["a.gno"])
	}
	if _, _, err := Fix(src(vars, ""), "Set", "realm-trust", owner, ""); err == nil {
		t.Fatal("ownerWallet only contains an admin word: no compare, no exact name, must refuse")
	}
	sub := `var feeOwner = address("` + owner + `")` + "\n"
	if _, _, err := Fix(src(sub, ""), "Set", "realm-trust", owner, ""); err == nil {
		t.Fatal("a lone feeOwner must not be bound as the admin")
	}
	exact := `var ownerAddr = address("` + owner + `")` + "\n" + `var treasury = address("` + owner + `")` + "\n"
	if out, _, err := Fix(src(exact, ""), "Set", "realm-trust", owner, ""); err != nil || !strings.Contains(out["a.gno"], InlineGuardName+"(ownerAddr, cur)") {
		t.Fatalf("want ownerAddr: %v", err)
	}
	both := vars + `var x = address("` + owner + `")` + "\n"
	twoCmp := "\tif cur.Previous().Address() != boss && cur.Previous().Address() != x {\n\t\tpanic(\"no\")\n\t}\n"
	if _, _, err := Fix(src(both, twoCmp), "Set", "realm-trust", owner, ""); err == nil {
		t.Fatal("two compared candidates must refuse")
	}
	lit := "type cfg struct{ Admin address }\n\nvar conf = cfg{Admin: address(\"" + owner + "\")}\nvar admins = []address{address(\"" + owner + "\")}\n"
	if _, _, err := Fix(src(lit, ""), "Set", "realm-trust", owner, ""); err == nil || !strings.Contains(err.Error(), "no package variable") {
		t.Fatalf("a struct or slice holding the address is not the admin var: %v", err)
	}
}

// A one-line body still gets the guard as a statement of its own (QA: it used
// to be glued to the first statement and the fixed clone did not parse).
func TestFixRealmTrustOneLineBody(t *testing.T) {
	owner := "g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug"
	files := map[string]string{"gnomod.toml": "module = \"gno.land/r/x/y\"\n",
		"a.gno": "package y\n\nvar admin = address(\"" + owner + "\")\n\nfunc Set(cur realm, a address) { _ = a }\n"}
	out, _, err := Fix(files, "Set", "realm-trust", owner, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := analyze.Parse(out); err != nil {
		t.Fatalf("fixed one-line body does not parse: %v\n%s", err, out["a.gno"])
	}
}

// The unsafe import is dropped however it is written: with a trailing
// comment, as the only spec of a group, or as a lone import line (a2a r07).
func TestFixDropsCommentedImport(t *testing.T) {
	owner := "g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug"
	body := "\n\nvar admin = address(\"" + owner + "\")\n\nfunc S(cur realm, a address) {\n\tif unsafe.OriginCaller() != admin {\n\t\tpanic(\"no\")\n\t}\n\t_ = strings.ToLower(\"\")\n}\n"
	for name, imp := range map[string]string{
		"grouped, commented": "import (\n\t\"strings\"\n\t\"chain/runtime/unsafe\" // for OriginCaller\n)",
		"lone, commented":    "import \"strings\"\nimport \"chain/runtime/unsafe\" // origin",
		"only spec of group": "import \"strings\"\nimport (\n\t\"chain/runtime/unsafe\"\n)",
	} {
		src := "package x\n\n" + imp + body
		out, _, err := Fix(map[string]string{"x.gno": src}, "S", "origin-trust", owner, "")
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		s := out["x.gno"]
		if strings.Contains(s, "chain/runtime/unsafe") || !strings.Contains(s, "\"strings\"") {
			t.Fatalf("%s: import not dropped cleanly:\n%s", name, s)
		}
		if _, _, err := analyze.Parse(out); err != nil {
			t.Fatalf("%s: does not parse: %v\n%s", name, err, s)
		}
	}
}
