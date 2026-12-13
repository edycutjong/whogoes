package fingerprint

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/edycutjong/whogoes/internal/analyze"
)

type fakeQ map[string]string

func (f fakeQ) Query(path, data string) (string, error) {
	v, ok := f[path+" "+data]
	if !ok {
		return "", fmt.Errorf("no %s %s", path, data)
	}
	return v, nil
}

func TestReadNormalizeDiff(t *testing.T) {
	clone := "gno.land/r/g1o/w1x3/tok"
	q := fakeQ{
		"vm/qrender " + clone + ":":                        "# Tok\n\nadmin: g1owner\n\nhome: " + clone + "\n",
		"vm/qeval " + clone + ".Admin()":                   `("g1owner" .uverse.address)`,
		"vm/qeval " + clone + `.BalanceOf(address("g1a"))`: "(0 int64)",
		"vm/qeval " + clone + `.BalanceOf(address("g1h"))`: "(0 int64)",
	}
	sp := Spec{Path: clone, HasRender: true,
		Getters: []analyze.Func{{Name: "Admin"}, {Name: "BalanceOf", Params: []analyze.Param{{Name: "a", Type: "address"}}}},
		IDs:     []string{"g1a", "g1h"}, Norm: map[string]string{clone: "$CLONE", "g1h": "$HOP_ADDR"}}
	s0, err := Read(q, sp)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(s0.Render, "|") != "# Tok|admin: g1owner|home: $CLONE" {
		t.Fatalf("render %q", s0.Render)
	}
	if _, ok := s0.Getters[`BalanceOf(address("$HOP_ADDR"))`]; !ok {
		t.Fatalf("getter keys not normalized: %v", s0.Getters)
	}
	q["vm/qrender "+clone+":"] = "# Tok\n\nadmin: g1atk\n\nhome: " + clone + "\n"
	q["vm/qeval "+clone+".Admin()"] = `("g1atk" .uverse.address)`
	s1, _ := Read(q, sp)
	d := Diff(s0, s1, nil)
	want := []string{"+ render: admin: g1atk", "- render: admin: g1owner", `~ Admin(): ("g1owner" .uverse.address) -> ("g1atk" .uverse.address)`}
	if !Equal(d, want) {
		t.Fatalf("diff %q", d)
	}
	if len(Diff(s0, s0, nil)) != 0 || SHA(s0) == SHA(s1) {
		t.Fatal("identity diff or sha")
	}
}

func TestVolatile(t *testing.T) {
	a := State{Render: []string{"x", "height: 5", "posts 3 · at block 5", "day Mon"}, Getters: map[string]string{"N()": "1", "T()": "5", "Day()": "Mon"}}
	b := State{Render: []string{"x", "height: 6", "posts 3 · at block 6", "day Tue"}, Getters: map[string]string{"N()": "1", "T()": "6", "Day()": "Tue"}}
	drop, volatile := Volatile(a, b)
	if !drop[MaskKey("height: #", 0)] || !drop[MaskKey("posts # · at block #", 1)] || drop[MaskKey("posts # · at block #", 0)] ||
		!drop["day Mon"] || !drop["day Tue"] || drop["x"] || drop["height: 5"] || drop[GetterKey("T()")] || !drop[GetterKey("Day()")] {
		t.Fatalf("drop %v", drop)
	}
	want := []string{"Day()", "T() (digits masked)", "render: height: #", "render: posts # · at block #"}
	if len(volatile) != len(want) {
		t.Fatalf("volatile %q", volatile)
	}
	for i := range want {
		if volatile[i] != want[i] {
			t.Fatalf("volatile %q, want %q", volatile, want)
		}
	}
	// a2a r04: the moving number never reaches a diff (round 3 left "+ height: 7"
	// in it, so two owner baselines on a height-printing Render never matched)
	c := State{Render: []string{"x", "height: 7", "posts 3 · at block 7", "day Wed", "new"}, Getters: map[string]string{"N()": "1", "T()": "7", "Day()": "Wed"}}
	if d := Diff(a, c, drop); len(d) != 2 || d[0] != "+ render: day Wed" || d[1] != "+ render: new" {
		t.Fatalf("diff with masks: %q", d)
	}
	// the real effect on a masked line still shows (only the moving run is masked)
	e := State{Render: []string{"x", "height: 9", "posts 4 · at block 9", "day Mon"}, Getters: map[string]string{"N()": "2", "T()": "9", "Day()": "Thu"}}
	d := Diff(a, e, drop)
	wd := []string{"+ render: posts 4 · at block #", "- render: posts 3 · at block #", "~ N(): 1 -> 2"}
	if len(d) != len(wd) {
		t.Fatalf("diff %q", d)
	}
	for i := range wd {
		if d[i] != wd[i] {
			t.Fatalf("diff %q, want %q", d, wd)
		}
	}
}

// A getter that mixes the block height with state (a2a r04, grok P0 shape):
// dropping it whole would erase the owner's motto change, so an impostor that
// only bumped Calls would compare equal to the owner. Masking keeps the motto.
func TestMixedGetterKeepsState(t *testing.T) {
	a := State{Getters: map[string]string{"Info()": "h=10 motto=old", "Calls()": "0"}}
	b := State{Getters: map[string]string{"Info()": "h=11 motto=old", "Calls()": "0"}}
	drop, _ := Volatile(a, b)
	owner := Diff(a, State{Getters: map[string]string{"Info()": "h=12 motto=new", "Calls()": "1"}}, drop)
	imp := Diff(a, State{Getters: map[string]string{"Info()": "h=14 motto=old", "Calls()": "1"}}, drop)
	if Equal(owner, imp) || len(owner) != 2 || len(imp) != 1 {
		t.Fatalf("owner %q impostor %q", owner, imp)
	}
	same := Diff(a, State{Getters: map[string]string{"Info()": "h=20 motto=new", "Calls()": "1"}}, drop)
	if !Equal(owner, same) {
		t.Fatalf("same effect at another height must compare equal: %q vs %q", owner, same)
	}
}

// Two effects that move a different number of copies of the same render line
// must not compare equal: the owner removing one of three "- pint" lines is not
// the same effect as an impostor removing two of them.
func TestDiffKeepsMultiplicity(t *testing.T) {
	base := State{Render: []string{"- pint", "- pint", "- pint", "total"}}
	ownerAfter := State{Render: []string{"- pint", "- pint", "total"}}
	impostorAfter := State{Render: []string{"- pint", "total"}}
	dOwner, dImp := Diff(base, ownerAfter, nil), Diff(base, impostorAfter, nil)
	if Equal(dOwner, dImp) {
		t.Fatalf("different copy counts compared equal: %v vs %v", dOwner, dImp)
	}
	if len(dOwner) != 1 || len(dImp) != 2 || dImp[0] != "- render: - pint" {
		t.Fatalf("diff lines: owner %v, impostor %v", dOwner, dImp)
	}
	gained := Diff(ownerAfter, base, nil)
	if len(gained) != 1 || gained[0] != "+ render: - pint" {
		t.Fatalf("gained: %v", gained)
	}
	if d := Diff(base, impostorAfter, map[string]bool{"- pint": true}); len(d) != 0 {
		t.Fatalf("dropped volatile line still diffed: %v", d)
	}
}

// A caller-keyed writer (shiplog-style Register, a2a r04): the stranger's
// effect names the stranger where the owner's named the owner, whole and in the
// short form a Render prints. Equal as the caller; never when the owner's own
// effect already mentions the stranger; never for a partial write.
func TestEqualAsCaller(t *testing.T) {
	const own = "g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug"
	const str = "g1lgzh4yj7xm32vr92ptq9uzmg9etnev3uxrwmrd"
	dOwner := []string{"+ render: owner: `" + own + "`", "+ render: | [wgt](wgt) | `g1dq0tr3…djug` | 0 |", "~ Total(): 0 -> 1"}
	sort.Strings(dOwner)
	stranger := []string{"+ render: owner: `" + str + "`", "+ render: | [wgt](wgt) | `g1lgzh4y…wmrd` | 0 |", "~ Total(): 0 -> 1"}
	sort.Strings(stranger)
	if Equal(stranger, dOwner) || !EqualAsCaller(stranger, dOwner, str, own) {
		t.Fatal("caller-keyed effect must be equal as the caller, and only as the caller")
	}
	partial := []string{"~ Total(): 0 -> 1"}
	if EqualAsCaller(partial, dOwner, str, own) {
		t.Fatal("a partial write is not the owner's effect")
	}
	mentions := []string{"+ render: paid `" + str + "`"}
	if EqualAsCaller(mentions, mentions, str, own) {
		t.Fatal("an owner effect that names the stranger must refuse the substitution")
	}
	other := []string{"+ render: owner: `g1rjamajw93zr586037wzujj9ckqaluf4rlvpvkv`", "+ render: | [wgt](wgt) | `g1rjamaj…pvkv` | 0 |", "~ Total(): 0 -> 1"}
	sort.Strings(other)
	if EqualAsCaller(other, dOwner, str, own) {
		t.Fatal("a third address is not the caller")
	}
}

// Two same-shape rows whose clock moved: only the clock run is masked, never
// the row id, so different new rows never compare equal (a2a r04 QA).
func TestMaskKeepsRowIDs(t *testing.T) {
	a := State{Render: []string{"- entry 1: 5", "- entry 2: 5"}}
	b := State{Render: []string{"- entry 1: 6", "- entry 2: 6"}}
	drop, _ := Volatile(a, b)
	if drop[MaskKey("- entry #: #", 0)] || !drop[MaskKey("- entry #: #", 1)] {
		t.Fatalf("drop %v", drop)
	}
	owner := Diff(a, State{Render: []string{"- entry 1: 7", "- entry 2: 7", "- entry 3: 7"}}, drop)
	imp := Diff(a, State{Render: []string{"- entry 1: 8", "- entry 2: 8", "- entry 9: 8"}}, drop)
	if Equal(owner, imp) || len(owner) != 1 || owner[0] != "+ render: - entry 3: #" {
		t.Fatalf("owner %q impostor %q", owner, imp)
	}
}

// The short-address form only matches a whole token, and a stranger effect
// that already names the owner refuses the substitution.
func TestAsCallerBoundaries(t *testing.T) {
	const own = "g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug"
	const str = "g1lgzh4yj7xm32vr92ptq9uzmg9etnev3uxrwmrd"
	if got := asCaller("log1lgzh4y…wmrdx", str, own); got != "log1lgzh4y…wmrdx" {
		t.Fatalf("matched inside a longer token: %q", got)
	}
	a := []string{"+ render: donor " + str + " beneficiary " + own}
	b := []string{"+ render: donor " + own + " beneficiary " + own}
	if EqualAsCaller(a, b, str, own) {
		t.Fatal("a stranger effect naming the owner must not merge identities")
	}
}

// PkgIDHex matches the VM's object ids: the vector is sha256 of the path with
// the first nibble cleared, computed outside Go (a2a r08).
func TestPkgIDHex(t *testing.T) {
	path := "gno.land/r/g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug/wtestx1/tabtoken"
	if got := PkgIDHex(path); got != "094b57052b0471a98767af474b0965258d279129" {
		t.Fatalf("PkgIDHex = %s", got)
	}
	s := Spec{Norm: map[string]string{PkgIDHex(path): "$CLONE_PKG"}}
	if got := s.normalize("(ref(" + PkgIDHex(path) + ":35) map[int]bool)"); got != "(ref($CLONE_PKG:35) map[int]bool)" {
		t.Fatalf("normalize = %s", got)
	}
}
