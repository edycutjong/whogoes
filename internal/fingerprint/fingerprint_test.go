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
	a := State{Render: []string{"x", "height: 5"}, Getters: map[string]string{"N()": "1", "T()": "5"}}
	b := State{Render: []string{"x", "height: 6"}, Getters: map[string]string{"N()": "1", "T()": "6"}}
	lines, volatile := Volatile(a, b)
	if !lines["height: 5"] || !lines["height: 6"] || lines["x"] || len(volatile) != 1 || volatile[0] != "T()" || !lines[GetterKey("T()")] {
		t.Fatalf("lines %v volatile %v", lines, volatile)
	}
	c := State{Render: []string{"x", "height: 7", "new"}, Getters: a.Getters}
	if d := Diff(a, c, lines); len(d) != 2 { // "+ new" and "+ height: 7" (not in the drop set)
		t.Fatalf("diff with drop: %q", d)
	}
	// a clock getter moving is set aside; a stable getter moving is still the effect
	e := State{Render: a.Render, Getters: map[string]string{"N()": "2", "T()": "9"}}
	if d := Diff(a, e, lines); len(d) != 1 || d[0] != "~ N(): 1 -> 2" {
		t.Fatalf("volatile getter not dropped, or stable getter lost: %q", d)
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
