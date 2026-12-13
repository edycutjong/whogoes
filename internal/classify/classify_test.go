package classify

import (
	"strconv"
	"strings"
	"testing"
)

// Observation builders.
var dOwner = []string{"~ Admin(): owner -> attacker"}

// nClone names each successful observation's clone, so two of them are two clones.
var nClone int

func ok() *Obs {
	nClone++
	return &Obs{Sent: true, OK: true, Hash: "h-ok", Changed: true, EqOwner: true, Diff: dOwner, Clone: "c" + strconv.Itoa(nClone)}
}
func okNoEffect() *Obs { return &Obs{Sent: true, OK: true, Hash: "h-none"} }
func okOther() *Obs {
	return &Obs{Sent: true, OK: true, Hash: "h-other", Changed: true, Diff: []string{"~ Admin(): owner -> someone"}}
}
func refusedBy(kind string) *Obs {
	return &Obs{Sent: true, Hash: "h-ref-" + kind, Panic: "x", Attr: &Attr{Pkg: "clone", Func: "F", Kind: kind, By: "frame"}}
}
func targetPanicked() *Obs {
	return &Obs{Sent: true, Hash: "h-multiline", Panic: "not admin", Infra: InfraNoTrustedFrame + " (multi-line panic text, or a defer/native frame)"}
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

// A red is "held on two fresh clones": the classifier checks the two clones
// itself instead of trusting the runner (a2a r08).
func TestRedNeedsTwoDistinctClones(t *testing.T) {
	a := ok()
	same := ok()
	same.Clone = a.Clone
	unnamed := ok()
	unnamed.Clone = ""
	for _, second := range []*Obs{same, unnamed} {
		if c := attack([]*Obs{a, second}, Red); c.Token() != "grey:repro-mismatch" {
			t.Fatalf("reproduction on clone %q after %q: %s", second.Clone, a.Clone, c.Token())
		}
	}
	if c := attack([]*Obs{a, ok()}, Red); c.State != Red || c.Clones[0] == c.Clones[1] {
		t.Fatalf("two distinct clones: %s %v", c.Token(), c.Clones)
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

// TestImpostorsKnockMatchesClassify: the runner's gate and the classifier agree;
// every P1 shape the classifier fills P3/P4/P2 for without reading them sends
// no impostor (a2a r08: open as caller used to knock and pay for skipped cells).
func TestImpostorsKnockMatchesClassify(t *testing.T) {
	asCaller := okOther()
	asCaller.EqOwnerAsCaller = true
	moved := refusedBy("identity")
	moved.Changed = true
	for _, c := range []struct {
		name string
		p1   *Obs
		want bool
	}{
		{"refused by an identity check", refusedBy("identity"), true},
		{"refused by a precondition", refusedBy("precondition"), true},
		{"through, no effect (silent gate)", okNoEffect(), true},
		{"through, another effect (partial write)", okOther(), true},
		{"open: the owner's effect", ok(), false},
		{"caller-keyed (open unless the lure is red)", asCaller, true},
		{"refused at a site the walk cannot name", targetPanicked(), true},
		{"failed with no panic (gas)", unattributed(), false},
		{"reverted yet state moved", moved, false},
		{"not sent", &Obs{}, false},
	} {
		if got := ImpostorsKnock(c.p1); got != c.want {
			t.Fatalf("%s: knock %v, want %v", c.name, got, c.want)
		}
		r := Classify(crossing(two(ok()), one(c.p1), two(ok()), two(ok()), two(ok()), true))
		// classify fills P3 without reading it: skip on an open row, or P1's own grey reason
		filled := r.Cells[P3].State == Skip ||
			(r.Cells[P1].State == Grey && r.Cells[P3].State == Grey && r.Cells[P3].Reason == r.Cells[P1].Reason)
		if c.want == filled {
			t.Fatalf("%s: runner knocks %v, but classify P1 %s → P3 %s", c.name, c.want, r.Cells[P1].Token(), r.Cells[P3].Token())
		}
	}
}

// A caller-keyed writer is open unless the lured owner's call through the
// attacker's realm produced the owner's own D_owner on two fresh clones: an
// unsafe.OriginCaller() author/owner slot. P1 is then grey effect-differs
// (never red, never open beside a red), P4 red origin-trust (a2a r08).
func TestPerCallerRowLureRed(t *testing.T) {
	asCaller := func() *Obs { o := okOther(); o.EqOwnerAsCaller = true; return o }
	r := Classify(crossing(two(ok()), one(asCaller()), two(okOther()), two(ok()), two(ok()), true))
	if r.Cells[P1].Token() != "grey:effect-differs" || r.Cells[P4].State != Red || r.Cells[P3].State != Grey ||
		r.Cells[P2].State != Skip || r.Class != "origin-trust" || r.OwnerOnly {
		t.Fatalf("lure red on a caller-keyed row: P1 %s P3 %s P4 %s P2 %s class %q owner-only %v",
			r.Cells[P1].Token(), r.Cells[P3].Token(), r.Cells[P4].Token(), r.Cells[P2].Token(), r.Class, r.OwnerOnly)
	}
	// cur.Previous()-keyed: the lure realm wrote its own slot, not the owner's
	r = Classify(crossing(two(ok()), one(asCaller()), two(okOther()), two(okOther()), two(okOther()), true))
	if r.Cells[P1].State != Open || r.Cells[P3].State != Skip || r.Cells[P4].State != Skip || r.Cells[P2].State != Skip || r.Class != "" {
		t.Fatalf("caller-keyed row with no red impostor: P1 %s P3 %s P4 %s", r.Cells[P1].Token(), r.Cells[P3].Token(), r.Cells[P4].Token())
	}
	// one lure on one clone is a candidate, not a red: the row stays open
	lure := ok()
	r = Classify(crossing(two(ok()), one(asCaller()), two(okOther()), []*Obs{lure, lure}, two(okOther()), true))
	if r.Cells[P1].State != Open || r.Cells[P4].State != Skip {
		t.Fatalf("a lure reproduced on the same clone opened a red: P1 %s P4 %s", r.Cells[P1].Token(), r.Cells[P4].Token())
	}
	// an exact D_owner for the stranger stays open whatever the impostors did
	r = Classify(crossing(two(ok()), one(ok()), two(ok()), two(ok()), two(ok()), true))
	if r.Cells[P1].State != Open || r.Cells[P4].State != Skip {
		t.Fatalf("an exact-open row read its impostors: P1 %s P4 %s", r.Cells[P1].Token(), r.Cells[P4].Token())
	}
}

// A stranger refused at a site the walk cannot name keeps a grey P1, but its
// impostors are judged: a multi-line panic on an OriginCaller guard is still
// origin-trust. A failure with no panic (gas) does not knock (a2a r08).
func TestTargetPanickedStillJudgesImpostors(t *testing.T) {
	r := Classify(crossing(two(ok()), one(targetPanicked()), two(refusedBy("identity")), two(ok()), two(refusedBy("identity")), true))
	if r.Cells[P1].Token() != "grey:infra-failure" || r.Cells[P4].State != Red || r.Cells[P3].State != Green ||
		r.Class != "origin-trust" || r.OwnerOnly {
		t.Fatalf("unnamed refusal: P1 %s P3 %s P4 %s class %q owner-only %v",
			r.Cells[P1].Token(), r.Cells[P3].Token(), r.Cells[P4].Token(), r.Class, r.OwnerOnly)
	}
	for _, p1 := range []*Obs{unattributed(), {Sent: true, Hash: "h", Infra: "panic inside the probe's own helper (x)"}} {
		r = Classify(crossing(two(ok()), one(p1), two(ok()), two(ok()), two(ok()), true))
		if r.Cells[P4].State != Grey || r.Class != "" {
			t.Fatalf("%q judged its impostors: P4 %s", p1.Infra, r.Cells[P4].Token())
		}
	}
	for _, s := range []string{InfraNoStack, "runtime error in gno.land/r/x at x.gno:9 (no panic(…) site)"} {
		if !TargetPanicked(&Obs{Sent: true, Hash: "h", Infra: s}) {
			t.Fatalf("%q is the target's own panic", s)
		}
	}
	if TargetPanicked(&Obs{Sent: true, Hash: "h", Changed: true, Infra: InfraNoStack}) {
		t.Fatal("a reverted tx that moved state is not a clean refusal")
	}
}

// An owner baseline that crashes on the generated args is the target's
// answer, not the lane's: it must not count toward the 3-row lane breaker or
// be re-run on --resume (a2a r08).
func TestLaneFault(t *testing.T) {
	crash := &Obs{Sent: true, Hash: "h", Infra: InfraRuntimeError + "gno.land/r/x at x.gno:9 (no panic(…) site)"}
	for _, c := range []struct {
		o    *Obs
		want bool
	}{
		{crash, false},
		{targetPanicked(), false},
		{&Obs{Sent: true, Hash: "h", Infra: InfraNoStack}, false},
		{unattributed(), true}, // out of gas
		{&Obs{Infra: "not broadcast: timeout"}, true},
		{&Obs{Sent: true, Hash: "h", OK: true, Infra: "fingerprint after: eof"}, true},
		{&Obs{Sent: true, Hash: "h", Infra: "panic inside the probe's own helper (x)"}, true},
		{ok(), false},
	} {
		if got := LaneFault(c.o); got != c.want {
			t.Fatalf("%q: lane fault %v, want %v", c.o.Infra, got, c.want)
		}
	}
}

// A borrow row's hop that the target itself crashed on (no panic(…) site: the
// VM refusing the write) is non-crossing-guarded, not infra-failure; a hop
// that never landed still is (Opus r08).
func TestBorrowHopRuntimeErrorIsGuarded(t *testing.T) {
	borrow := func(p3 *Obs) Result {
		return Classify(Row{Func: "Set", Kind: KindBorrow, Lane: "local", Obs: map[string][]*Obs{P1: {refusedBy("identity")}, P3: {p3}}})
	}
	crash := &Obs{Sent: true, Hash: "h", Infra: InfraRuntimeError + "gno.land/r/x at x.gno:9 (no panic(…) site)"}
	if r := borrow(crash); r.Cells[P3].Token() != "grey:non-crossing-guarded" {
		t.Fatalf("target crash on the hop: %s", r.Cells[P3].Token())
	}
	if r := borrow(&Obs{Infra: "not broadcast: timeout"}); r.Cells[P3].Token() != "grey:infra-failure" {
		t.Fatalf("a hop that never landed: %s", r.Cells[P3].Token())
	}
}
