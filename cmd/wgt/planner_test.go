package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/edycutjong/whogoes/internal/classify"
	"github.com/edycutjong/whogoes/internal/lane"
)

var eff = []string{"~ Admin(): owner -> attacker"}

func cellOf(state, reason, refuser string, effect []string) classify.Cell {
	return classify.Cell{State: state, Reason: reason, Refuser: refuser, Effect: effect, Hashes: []string{"h"}}
}

// a realm-trust row as the local lane saw it
func localRow() classify.Result {
	return classify.Result{Func: "SetBarkeep", OwnerOnly: true, Class: "realm-trust", RedSet: []string{"P3", "P4"}, Cells: map[string]classify.Cell{
		"P5": cellOf("ok", "", "", eff), "P1": cellOf("green", "", "taproom.SetBarkeep", nil),
		"P3": cellOf("red", "", "", eff), "P4": cellOf("red", "", "", eff), "P2": cellOf("latent", "", "", eff)}}
}

func remoteRow(mut func(r *classify.Result)) classify.Result {
	r := localRow()
	r.Cells = map[string]classify.Cell{}
	for p, c := range localRow().Cells {
		r.Cells[p] = c
	}
	r.Cells["P2"] = cellOf("grey", "msgrun-closed", "", nil)
	if mut != nil {
		mut(&r)
	}
	return r
}

func onyxAuditor(local ...classify.Result) *auditor {
	plan := &RunRecord{Lane: "local", MsgRunOpen: true}
	for _, r := range local {
		plan.Rows = append(plan.Rows, RowRec{Result: r})
	}
	return &auditor{l: lane.Onyx, plan: plan, rec: &RunRecord{Lane: "onyx"}}
}

func tok(r classify.Result) string {
	var s []string
	for _, p := range classify.Personas {
		s = append(s, r.Cells[p].Token())
	}
	return strings.Join(s, " ")
}

func TestLaneCheck(t *testing.T) {
	cases := []struct {
		name  string
		local []classify.Result
		mut   func(*classify.Result)
		want  string
		class string
		dis   int
	}{
		{"agreeing lanes; P2 closed remotely is expected", []classify.Result{localRow()}, nil,
			"ok green red red grey:msgrun-closed", "realm-trust", 0},
		{"P1 refused by another function: premise breaks, reds fall", []classify.Result{localRow()},
			func(r *classify.Result) { r.Cells["P1"] = cellOf("green", "", "taproom.Other", nil) },
			"ok grey:repro-mismatch grey:repro-mismatch grey:repro-mismatch grey:msgrun-closed", "", 1},
		{"owner baseline differs: every attack cell falls", []classify.Result{localRow()},
			func(r *classify.Result) { r.Cells["P5"] = cellOf("ok", "", "", []string{"~ Admin(): owner -> other"}) },
			// P1 too: a green needs P5 ok (the registry's closeRow; Opus a2a r08)
			"grey:repro-mismatch grey:repro-mismatch grey:repro-mismatch grey:repro-mismatch grey:msgrun-closed", "", 1},
		{"one red's effect differs: only that red falls, class follows", []classify.Result{localRow()},
			func(r *classify.Result) { r.Cells["P4"] = cellOf("red", "", "", []string{"~ other"}) },
			"ok green red grey:repro-mismatch grey:msgrun-closed", "realm-trust (stranger path)", 1},
		{"a remote cell that could not be judged is not a lane disagreement", []classify.Result{localRow()},
			func(r *classify.Result) { r.Cells["P1"] = cellOf("grey", "infra-failure", "", nil) },
			"ok grey:infra-failure red red grey:msgrun-closed", "realm-trust", 0},
		{"no local row: everything disagrees", nil, nil,
			"grey:repro-mismatch grey:repro-mismatch grey:repro-mismatch grey:repro-mismatch grey:msgrun-closed", "", 4},
	}
	for _, c := range cases {
		a := onyxAuditor(c.local...)
		r := remoteRow(c.mut)
		a.laneCheck(&r)
		if got := tok(r); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
		if r.Class != c.class {
			t.Errorf("%s: class %q, want %q", c.name, r.Class, c.class)
		}
		if len(a.rec.LaneDisagreements) != c.dis {
			t.Errorf("%s: %d disagreements, want %d: %v", c.name, len(a.rec.LaneDisagreements), c.dis, a.rec.LaneDisagreements)
		}
		for p, cell := range r.Cells {
			if cell.Reason == "repro-mismatch" && cell.Lane != "onyx" {
				t.Errorf("%s: rebuilt %s cell lost its lane tag", c.name, p)
			}
			if cell.State == classify.Red && !r.OwnerOnly {
				t.Errorf("%s: red %s on a row that is no longer owner-only", c.name, p)
			}
		}
	}
}

func TestPreflightRow(t *testing.T) {
	if why := (&auditor{l: lane.Local, failStreak: 9}).preflightRow(); why != "" {
		t.Errorf("local lane must never abort: %q", why)
	}
	if why := (&auditor{l: lane.Onyx, failStreak: 3}).preflightRow(); !strings.Contains(why, "3 consecutive") {
		t.Errorf("onyx breaker: %q", why)
	}
	if why := (&auditor{l: lane.Onyx, failStreak: 2}).preflightRow(); why != "" {
		t.Errorf("below the breaker: %q", why)
	}
}

func TestResumeRerunsUnjudgedRows(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "raw"), 0o755)
	os.WriteFile(filepath.Join(dir, "raw", "001-x.txt"), []byte("x"), 0o644)
	good := RowRec{Row: classify.Row{Obs: map[string][]*classify.Obs{"P5": {{Sent: true, OK: true}}}}, Result: classify.Result{Func: "A"}}
	bad := RowRec{Row: classify.Row{Obs: map[string][]*classify.Obs{"P5": {{Infra: "clone-failed: x"}}}}, Result: classify.Result{Func: "B"}}
	prev := RunRecord{Run: "r1", Lane: "onyx", TargetGnoSHA: "s", Rows: []RowRec{good, bad},
		Inventory: []Inv{{N: 4}, {N: 7}}, Repro: []Repro{{Func: "A"}, {Func: "B"}}}
	b, _ := json.Marshal(prev)
	os.WriteFile(filepath.Join(dir, "run.json"), b, 0o644)
	a := &auditor{l: lane.Onyx, run: "r1", dir: dir, rec: &RunRecord{TargetGnoSHA: "s"}}
	if err := a.resume(); err != nil {
		t.Fatal(err)
	}
	if len(a.rec.Rows) != 1 || a.rec.Rows[0].Result.Func != "A" || len(a.rec.Repro) != 1 {
		t.Fatalf("rows %d repro %d: the infra row must be re-run", len(a.rec.Rows), len(a.rec.Repro))
	}
	if a.n != 17 || a.seq != 1 {
		t.Fatalf("n=%d (want 7+10) seq=%d", a.n, a.seq)
	}
	if err := (&auditor{l: lane.Onyx, run: "r2", dir: dir, rec: &RunRecord{TargetGnoSHA: "s"}}).resume(); err == nil {
		t.Fatal("a checkpoint of another run must be refused")
	}
}
