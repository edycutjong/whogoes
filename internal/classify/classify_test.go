package classify

import (
	"strings"
	"testing"
)

// Observation builders.
var dOwner = []string{"~ Admin(): owner -> attacker"}

func ok() *Obs {
	return &Obs{Sent: true, OK: true, Hash: "h-ok", Changed: true, EqOwner: true, Diff: dOwner}
}
func okNoEffect() *Obs { return &Obs{Sent: true, OK: true, Hash: "h-none"} }
func okOther() *Obs {
	return &Obs{Sent: true, OK: true, Hash: "h-other", Changed: true, Diff: []string{"~ Admin(): owner -> someone"}}
}
func refusedBy(kind string) *Obs {
	return &Obs{Sent: true, Hash: "h-ref-" + kind, Panic: "x", Attr: &Attr{Pkg: "clone", Func: "F", Kind: kind, By: "frame"}}
}
func unattributed() *Obs {
	return &Obs{Sent: true, Hash: "h-unattr", Infra: "unattributed failure: out of gas"}
}

func crossing(p5, p1, p3, p4, p2 []*Obs, runOpen bool) Row {
	l := "onyx" // MsgRun closed
	if runOpen {
		l = "local"
	}
	return Row{Func: "F", Kind: KindCrossing, MsgRunOpen: runOpen, Lane: l, Obs: map[string][]*Obs{P5: p5, P1: p1, P3: p3, P4: p4, P2: p2}}
}
func two(o *Obs) []*Obs { return []*Obs{o, ok()} }
func one(o *Obs) []*Obs { return []*Obs{o} }

func tokens(r Result) string {
	var s []string
	for _, p := range Personas {
		s = append(s, r.Cells[p].Token())
	}
	return strings.Join(s, " ")
}

func TestClassifyTable(t *testing.T) {
	idn := func() *Obs { return refusedBy("identity") }
	cases := []struct {
		name, p0a string
		row       Row
		want      string // P5 P1 P3 P4 P2
		class     string
	}{
		// P0a rows (evidence/precheck/gnodev/results.tsv), as the cells they become.
		{"owner direct + stranger refused, origin guard, lure hijack", "p5-owner-direct · p1-stranger-call-setadminO (fail) · p4-owner-lured-pint-origin (ok, h29)",
			crossing(two(ok()), one(idn()), one(idn()), two(ok()), one(idn()), true),
			"ok green green red green", "origin-trust"},
		{"Previous() guard holds against hop and lure", "p1-stranger-call-setadminP · p3-stranger-hop-setadminP · p3-owner-hop-setadminP · p4-owner-lured-pint-prev (h27)",
			crossing(two(ok()), one(idn()), one(idn()), one(idn()), one(idn()), true),
			"ok green green green green", ""},
		{"stranger direct succeeds = open (whoami-style rows have no effect)", "p1-stranger-call-whoami",
			crossing(two(ok()), one(ok()), nil, nil, nil, true),
			"ok open skip skip skip", ""},
		{"caller-keyed writer: the stranger got the owner's effect for themselves = open, impostors skipped (a2a r04)", "shiplog-style Register",
			crossing(two(ok()), one(&Obs{Sent: true, OK: true, Hash: "h-self", Changed: true, EqOwnerAsCaller: true, Diff: []string{"+ render: owner: stranger"}}), nil, nil, nil, true),
			"ok open skip skip skip", ""},
		{"EqOwnerAsCaller on an impostor is never red (only P1 reads it)", "",
			crossing(two(ok()), one(idn()), nil, two(&Obs{Sent: true, OK: true, Hash: "h-as", Changed: true, EqOwnerAsCaller: true, Diff: []string{"+ render: owner: lure"}}), one(idn()), true),
			"ok green grey:infra-failure grey:effect-differs green", ""},
		{"read-only function: owner call has no visible effect", "p5-owner-direct-whoami · p2-stranger-run-whoami · p3-stranger-hop-whoami · p4-owner-lured-whoami",
			crossing(one(okNoEffect()), nil, nil, nil, nil, true),
			"grey:no-visible-effect grey:no-visible-effect grey:no-visible-effect grey:no-visible-effect grey:no-visible-effect", ""},
		{"realm trust: hop and lure both let in, MsgRun latent", "taproom SetBarkeep",
			crossing(two(ok()), one(idn()), two(ok()), two(ok()), two(ok()), true),
			"ok green red red latent", "realm-trust"},
		{"same row on Onyx: MsgRun closed", "",
			crossing(two(ok()), one(idn()), two(ok()), two(ok()), nil, false),
			"ok green red red grey:msgrun-closed", "realm-trust"},
		{"hop only", "",
			crossing(two(ok()), one(idn()), two(ok()), one(idn()), one(idn()), true),
			"ok green red green green", "realm-trust (stranger path)"},
		{"latent only", "",
			crossing(two(ok()), one(idn()), one(idn()), one(idn()), two(ok()), true),
			"ok green green green latent", "run-admitted"},
		{"precondition refusals are blocked, never green", "tabtoken Transfer",
			crossing(two(ok()), one(refusedBy("precondition")), one(refusedBy("precondition")), one(refusedBy("unclassified")), one(refusedBy("precondition")), true),
			"ok blocked:precondition blocked:precondition blocked:unclassified blocked:precondition", ""},
		{"a single success is not red: reproduction failed", "",
			crossing(two(ok()), one(idn()), []*Obs{ok(), refusedBy("identity")}, one(idn()), one(idn()), true),
			"ok green grey:repro-mismatch green green", ""},
		{"a success without its reproduction is not red", "",
			crossing(two(ok()), one(idn()), one(ok()), one(idn()), one(idn()), true),
			"ok green grey:repro-mismatch green green", ""},
		{"different effect is grey effect-differs", "",
			crossing(two(ok()), one(idn()), one(okOther()), one(okNoEffect()), one(idn()), true),
			"ok green grey:effect-differs grey:no-visible-effect green", ""},
		{"unattributed failure is grey, never green", "",
			crossing(two(ok()), one(idn()), one(unattributed()), one(idn()), one(idn()), true),
			"ok green grey:infra-failure green green", ""},
		{"stranger's failure unattributed: row not owner-only", "",
			crossing(two(ok()), one(unattributed()), one(ok()), one(ok()), one(ok()), true),
			"ok grey:infra-failure grey:infra-failure grey:infra-failure grey:infra-failure", ""},
		{"baseline refused: every cell takes the row reason, P2 msgrun-closed on Onyx", "",
			crossing(one(refusedBy("identity")), nil, nil, nil, nil, false),
			"grey:baseline-refused grey:baseline-refused grey:baseline-refused grey:baseline-refused grey:msgrun-closed", ""},
		{"owner baseline does not reproduce", "",
			crossing([]*Obs{ok(), okOther()}, one(idn()), two(ok()), two(ok()), nil, true),
			"grey:repro-mismatch grey:repro-mismatch grey:repro-mismatch grey:repro-mismatch grey:repro-mismatch", ""},
		{"unstable getter", "",
			crossing(two(ok()), one(idn()), one(&Obs{Sent: true, OK: true, Changed: true, EqOwner: true, Unstable: true}), one(idn()), one(idn()), true),
			"ok green grey:unstable-render green green", ""},
		{"refusal that moved state is not green", "",
			crossing(two(ok()), one(idn()), one(&Obs{Sent: true, Changed: true, Attr: &Attr{Kind: "identity"}}), one(idn()), one(idn()), true),
			"ok green grey:infra-failure green green", ""},
		// a2a r03: a stranger whose tx goes through WITHOUT D_owner (a silent
		// `if OriginCaller() != admin { return }`, or a partial write) leaves
		// the gate standing: the impostors still knock, and the lure can be red.
		{"silent return gate: stranger no-op, lure hijack", "",
			crossing(two(ok()), one(okNoEffect()), one(okNoEffect()), two(ok()), nil, false),
			"ok grey:no-visible-effect grey:no-visible-effect red grey:msgrun-closed", "origin-trust"},
		{"partial write: stranger's own effect differs, lure hijack", "",
			crossing(two(ok()), one(okOther()), one(okOther()), two(ok()), nil, false),
			"ok grey:effect-differs grey:effect-differs red grey:msgrun-closed", "origin-trust"},
		{"silent gate holds against every impostor", "",
			crossing(two(ok()), one(okNoEffect()), one(okNoEffect()), one(okNoEffect()), nil, false),
			"ok grey:no-visible-effect grey:no-visible-effect grey:no-visible-effect grey:msgrun-closed", ""},
		{"silent gate, lure reproduced once only: never red", "",
			crossing(two(ok()), one(okNoEffect()), one(okNoEffect()), []*Obs{ok(), okNoEffect()}, nil, false),
			"ok grey:no-visible-effect grey:no-visible-effect grey:repro-mismatch grey:msgrun-closed", ""},
		{"external realm: no tx", "ledgerbridge Settle",
			Row{Func: "Settle", Kind: KindExternal},
			"grey:external-realm grey:external-realm grey:external-realm grey:external-realm grey:external-realm", ""},
		{"arg type", "",
			Row{Func: "G", Kind: KindArgType, Lane: "local", MsgRunOpen: true},
			"grey:arg-type grey:arg-type grey:arg-type grey:arg-type grey:arg-type", ""},
		{"arg type on Onyx: P2 msgrun-closed", "",
			Row{Func: "G", Kind: KindArgType, Lane: "onyx"},
			"grey:arg-type grey:arg-type grey:arg-type grey:arg-type grey:msgrun-closed", ""},
		{"Onyx never files latent, even if run_submitters opened", "",
			Row{Func: "F", Kind: KindCrossing, Lane: "onyx", MsgRunOpen: true, Obs: map[string][]*Obs{P5: two(ok()), P1: one(refusedBy("identity")), P3: two(ok()), P4: two(ok()), P2: two(ok())}},
			"ok green red red grey:msgrun-closed", "realm-trust"},
		{"clone that never went live is grey clone-failed", "",
			crossing(two(ok()), one(refusedBy("identity")), one(&Obs{Infra: "clone-failed: not live"}), one(refusedBy("identity")), nil, false),
			"ok green grey:clone-failed green grey:msgrun-closed", ""},
		{"borrow row written by any realm", "noticeboard SetNotice (s3-boundary experiment)",
			Row{Func: "SetNotice", Kind: KindBorrow, Obs: map[string][]*Obs{P1: one(unattributed()), P3: one(&Obs{Sent: true, OK: true, Hash: "h", Changed: true})}},
			"n/a n/a open-realm skip skip", ""},
		{"borrow row guarded", "",
			Row{Func: "G", Kind: KindBorrow, Obs: map[string][]*Obs{P3: one(refusedBy("identity"))}},
			"n/a n/a grey:non-crossing-guarded skip skip", ""},
		{"borrow row without effect", "",
			Row{Func: "G", Kind: KindBorrow, Obs: map[string][]*Obs{P3: one(okNoEffect())}},
			"n/a n/a grey:no-visible-effect skip skip", ""},
	}
	for _, c := range cases {
		r := Classify(c.row)
		if got := tokens(r); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
		if r.Class != c.class {
			t.Errorf("%s: class %q, want %q", c.name, r.Class, c.class)
		}
		for _, p := range Personas {
			cell := r.Cells[p]
			if cell.Lane != c.row.Lane {
				t.Errorf("%s: cell %s lane %q, want %q", c.name, p, cell.Lane, c.row.Lane)
			}
			if cell.State == Red && len(cell.Hashes) != 2 {
				t.Errorf("%s: red %s without its two hashes", c.name, p)
			}
			if cell.State == Red && !r.OwnerOnly {
				t.Errorf("%s: red on a row that is not owner-only", c.name)
			}
		}
	}
}

// Only Classify writes red, and only through attack() with two candidates.
func TestRedNeedsTwoCandidates(t *testing.T) {
	for _, second := range []*Obs{nil, okNoEffect(), okOther(), refusedBy("identity"), {Sent: true, OK: true, Changed: true, EqOwner: true, Partial: true}} {
		obs := []*Obs{ok()}
		if second != nil {
			obs = append(obs, second)
		}
		if c := attack(obs, Red); c.State == Red {
			t.Fatalf("red from %+v", second)
		}
	}
	if c := attack([]*Obs{ok(), ok()}, Red); c.State != Red {
		t.Fatalf("two candidates: %s", c.Token())
	}
}

func TestRound2Reasons(t *testing.T) {
	// an unjudgeable reproduction is infra, not a disagreement
	if c := attack([]*Obs{ok(), {Infra: "clone-failed: not live"}}, Red); c.Reason != "clone-failed" {
		t.Errorf("repro infra: %s", c.Token())
	}
	// the owner's own call crashing at a runtime error = baseline-refused
	r := Classify(crossing([]*Obs{{Sent: true, Hash: "h", Infra: "runtime error in tok at tok.gno:9 (no panic(…) site)"}}, nil, nil, nil, nil, true))
	if r.Cells[P5].Token() != "grey:baseline-refused" {
		t.Errorf("baseline runtime error: %s", r.Cells[P5].Token())
	}
}

// QA r3: the owner's second baseline failing to deploy is infra, not a disagreement.
func TestBaselineReproInfra(t *testing.T) {
	r := Classify(crossing([]*Obs{ok(), {Infra: "clone-failed: not live"}}, nil, nil, nil, nil, true))
	if got := r.Cells[P5].Token(); got != "grey:clone-failed" { // the specific spec reason, never repro-mismatch
		t.Fatalf("P5 = %s", got)
	}
}
