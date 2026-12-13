package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/edycutjong/whogoes/internal/classify"
	"github.com/edycutjong/whogoes/internal/lane"
)

func rowWith(fn string, cells map[string]classify.Cell) RowRec {
	return RowRec{Result: classify.Result{Func: fn, Cells: cells}}
}

// TestWithheldCells: the rule-5 gate re-reads the run, not just the A14 list.
func TestWithheldCells(t *testing.T) {
	clear := map[string]classify.Cell{
		classify.P5: {State: classify.OK}, classify.P1: {State: classify.Green},
		classify.P3: {State: classify.Blocked}, classify.P4: {State: classify.Grey, Reason: "no-visible-effect"},
		classify.P2: {State: classify.Skip},
	}
	rec := &RunRecord{Rows: []RowRec{rowWith("Set", clear)}}
	if bad := withheldCells(rec); len(bad) != 0 {
		t.Fatalf("all-clear run withheld: %v", bad)
	}
	for _, c := range []struct {
		p    string
		cell classify.Cell
		want string
	}{
		{classify.P3, classify.Cell{State: classify.Red}, "Set/" + classify.P3 + " red"},
		{classify.P2, classify.Cell{State: classify.Latent}, "latent"},
		{classify.P1, classify.Cell{State: classify.Open}, "open"},
		{classify.P3, classify.Cell{State: classify.OpenRealm}, "open-realm"},
		{classify.P4, classify.Cell{State: classify.Grey, Reason: "effect-differs"}, "effect-differs"},
	} {
		m := map[string]classify.Cell{}
		for k, v := range clear {
			m[k] = v
		}
		m[c.p] = c.cell
		bad := withheldCells(&RunRecord{Rows: []RowRec{rowWith("Set", m)}})
		if len(bad) != 1 || !strings.Contains(bad[0], c.want) {
			t.Errorf("%s %s: got %v", c.p, c.cell.State, bad)
		}
	}
	// the owner baseline is never an attack cell
	m := map[string]classify.Cell{classify.P5: {State: classify.Red}}
	if bad := withheldCells(&RunRecord{Rows: []RowRec{rowWith("Set", m)}}); len(bad) != 0 {
		t.Errorf("P5 counted: %v", bad)
	}
}

// A run recorded on another chain (same lane name, e.g. before a testnet
// reset) is refused before any payload is written or any tx is sent.
func TestFileRefusesChainMismatch(t *testing.T) {
	dir := t.TempDir()
	rec := RunRecord{Lane: "local", ChainID: "dev-before-reset", Target: RegistryPath, Status: "complete"}
	b, _ := json.Marshal(rec)
	if err := os.WriteFile(filepath.Join(dir, "run.json"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	err := cmdFile([]string{dir, "--lane", "local"})
	if err == nil || !strings.Contains(err.Error(), "re-audit on dev") {
		t.Fatalf("want a chain-mismatch refusal, got %v", err)
	}
	if _, serr := os.Stat(filepath.Join(dir, "payload.wgt1")); serr == nil {
		t.Fatal("payload written despite the chain mismatch")
	}
}

// Outside a checkout the A14 allowlist is never read relative to the working
// directory, even when one sits there (a2a r04).
func TestA14GateFailsClosedOutsideRepo(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "evidence"), 0o755)
	os.WriteFile(filepath.Join(dir, "evidence", "a14-cleared.txt"), []byte("gno.land/r/x/y\n"), 0o644)
	wd, _ := os.Getwd()
	defer os.Chdir(wd)
	os.Chdir(dir)
	if a14Cleared(repoRoot(), "gno.land/r/x/y") {
		t.Fatal("allowlist read from the working directory")
	}
}

// The filed source hash is the .gno-only (path-independent) identity.
func TestEncodeFilesGnoSHA(t *testing.T) {
	gno := strings.Repeat("a", 64)
	rec := RunRecord{Lane: "local", ChainID: "dev", Run: "r1", Target: "gno.land/r/x/y", TargetSHA: strings.Repeat("b", 64), TargetGnoSHA: gno, Status: "complete"}
	p, err := Encode(&rec, "seeded", "296f29a")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(p, "wgt1|gno.land/r/x/y|seeded|"+gno+"|dev|") {
		t.Fatalf("header: %q", strings.SplitN(p, "\n", 2)[0])
	}
	rec.TargetGnoSHA = ""
	if _, err := Encode(&rec, "seeded", "296f29a"); err == nil {
		t.Fatal("a run without target_gno_sha256 must not be filed under the .gno label")
	}
}

// TestFileKindFollowsTarget: the registry cannot tell whose realm it is, so the
// CLI never lets --kind relabel one (a third-party realm as "seeded").
func TestFileKindFollowsTarget(t *testing.T) {
	own := "gno.land/r/" + lane.Owner.Address + "/wtx1/tabtoken"
	other := "gno.land/r/g1qqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqq/someone"
	for _, c := range []struct{ target, flag, want string }{
		{RegistryPath, "", "self"}, {own, "", "seeded"}, {other, "", "third-party"},
		{own, "seeded", "seeded"}, {other, "third-party", "third-party"},
	} {
		if got, err := fileKind(c.target, c.flag); err != nil || got != c.want {
			t.Fatalf("%s --kind %q: %q %v, want %q", c.target, c.flag, got, err, c.want)
		}
	}
	for _, c := range []struct{ target, flag string }{
		{other, "seeded"}, {other, "self"}, {own, "third-party"}, {own, "self"}, {RegistryPath, "seeded"},
	} {
		if _, err := fileKind(c.target, c.flag); err == nil {
			t.Fatalf("%s --kind %s accepted", c.target, c.flag)
		}
	}
}

// TestAuditIDFromFiledReceipts: every committed onyx-1 filing receipt yields its
// audit id from the one "(<id> uint64)" line, never from the echoed payload.
func TestAuditIDFromFiledReceipts(t *testing.T) {
	want := map[string]uint64{"tabtoken": 1, "strongbox": 2, "ledgerbridge": 3, "noticeboard": 4}
	for s, id := range want {
		b, err := os.ReadFile(filepath.Join("..", "..", "evidence", "runs", "onyx-tpwmt6", s, "filed-onyx.txt"))
		if err != nil {
			t.Fatal(err)
		}
		m := uintData.FindAllStringSubmatch(string(b), -1)
		if len(m) != 1 || m[0][1] != strconv.FormatUint(id, 10) {
			t.Fatalf("%s: %v, want one line with %d", s, m, id)
		}
	}
	if m := uintData.FindAllStringSubmatch("# cmd -args W|(9 uint64)\n(3 uint64)\n\nOK!\n", -1); len(m) != 1 || m[0][1] != "3" {
		t.Fatalf("an id inside a longer line counted: %v", m)
	}
}

// TestResumeNeedsTheSameObservation: a checkpoint from another chain or
// another target path is never continued, even with identical source bytes
// (a2a r08: only run, lane and source were compared).
func TestResumeNeedsTheSameObservation(t *testing.T) {
	src := filepath.Join("..", "..", "evidence", "runs", "onyx-tpwmt6", "tabtoken", "run.json")
	b, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	var prev RunRecord
	if err := json.Unmarshal(b, &prev); err != nil {
		t.Fatal(err)
	}
	l, err := lane.ByName("onyx")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name          string
		chain, target string
		ok            bool
	}{
		{"same observation", prev.ChainID, prev.Target, true},
		{"chain reset under the same lane", "onyx-2", prev.Target, false},
		{"another realm with the same bytes", prev.ChainID, prev.Target + "2", false},
	} {
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, "run.json"), b, 0o644)
		a := &auditor{dir: dir, run: prev.Run, l: l,
			rec: &RunRecord{Lane: prev.Lane, ChainID: c.chain, Target: c.target, TargetGnoSHA: prev.TargetGnoSHA}}
		if err := a.resume(); (err == nil) != c.ok {
			t.Fatalf("%s: resume error %v, want ok=%v", c.name, err, c.ok)
		}
		if c.ok && a.prevRewrite == nil {
			t.Fatalf("%s: the checkpoint's rewrite was not kept for comparison", c.name)
		}
	}
}

// TestEncodeBorrowSignatureAndRedProofs: a borrow row is filed with its real
// signature, and a red cell whose two proofs are one tx or one clone is never
// encoded (the deployed registry counts two entries without comparing them).
func TestEncodeBorrowSignatureAndRedProofs(t *testing.T) {
	load := func(s string) RunRecord {
		b, err := os.ReadFile(filepath.Join("..", "..", "evidence", "runs", "onyx-tpwmt6", s, "run.json"))
		if err != nil {
			t.Fatal(err)
		}
		var r RunRecord
		if err := json.Unmarshal(b, &r); err != nil {
			t.Fatal(err)
		}
		return r
	}
	nb := load("noticeboard")
	p, err := Encode(&nb, "seeded", OnyxCommit)
	if err != nil || !strings.Contains(p, "R|SetNotice|"+b64("SetNotice(s string)")+"\n") {
		t.Fatalf("borrow row signature: %v\n%s", err, p)
	}
	tt := load("tabtoken")
	if _, err := Encode(&tt, "seeded", OnyxCommit); err != nil {
		t.Fatalf("the filed red row no longer encodes: %v", err)
	}
	for i, row := range tt.Rows {
		for pp, c := range row.Result.Cells {
			if c.State == classify.Red {
				c.Hashes = []string{c.Hashes[0], c.Hashes[0]}
				tt.Rows[i].Result.Cells[pp] = c
			}
		}
	}
	if _, err := Encode(&tt, "seeded", OnyxCommit); err == nil || !strings.Contains(err.Error(), "two different txs") {
		t.Fatalf("a red cell with one tx twice was encoded: %v", err)
	}
}

// TestResumeReRunsALaneFaultInAFixProof: a red row whose fix proof met a lane
// fault (an RPC read that timed out) is re-run on --resume, not frozen as
// "not verified"; the target's own panic in a fix proof is kept (a2a r08).
func TestResumeReRunsALaneFaultInAFixProof(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "evidence", "runs", "onyx-tpwmt6", "tabtoken", "run.json"))
	if err != nil {
		t.Fatal(err)
	}
	l, err := lane.ByName("onyx")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		infra string
		kept  bool
	}{
		{"", true},
		{"fingerprint after: read killed after 30s", false},
		{classify.InfraRuntimeError + "gno.land/r/x at x.gno:3 (no panic(…) site)", true},
	} {
		var prev RunRecord
		if err := json.Unmarshal(b, &prev); err != nil {
			t.Fatal(err)
		}
		if len(prev.Fix) == 0 {
			t.Fatal("the onyx tabtoken run has no fix proof")
		}
		fn := prev.Fix[0].Func
		for _, o := range prev.Fix[0].Attacks {
			o.Infra = c.infra
			break
		}
		nb, _ := json.Marshal(prev)
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, "run.json"), nb, 0o644)
		a := &auditor{dir: dir, run: prev.Run, l: l,
			rec: &RunRecord{Lane: prev.Lane, ChainID: prev.ChainID, Target: prev.Target, TargetGnoSHA: prev.TargetGnoSHA}}
		if err := a.resume(); err != nil {
			t.Fatal(err)
		}
		kept := false
		for _, r := range a.rec.Rows {
			if r.Result.Func == fn {
				kept = true
			}
		}
		if kept != c.kept {
			t.Fatalf("fix attack infra %q: row %s kept %v, want %v", c.infra, fn, kept, c.kept)
		}
	}
}

// TestRule5ReadsObservations: a grey cell whose first knock got the owner's
// effect (the reproduction failed) and a lane disagreement both keep a
// third-party run private; the committed audit-6 runs stay publishable
// (Opus r08: rule 5 read cell states only).
func TestRule5ReadsObservations(t *testing.T) {
	hit := &classify.Obs{Sent: true, OK: true, Changed: true, EqOwner: true, Hash: "h1"}
	row := RowRec{Row: classify.Row{Func: "F", Obs: map[string][]*classify.Obs{classify.P4: {hit, {Sent: true}}}},
		Result: classify.Result{Func: "F", Cells: map[string]classify.Cell{classify.P5: {State: classify.OK},
			classify.P1: {State: classify.Green}, classify.P3: {State: classify.Green},
			classify.P4: {State: classify.Grey, Reason: "repro-mismatch"}, classify.P2: {State: classify.Grey, Reason: "msgrun-closed"}}}}
	if bad := withheldCells(&RunRecord{Rows: []RowRec{row}}); len(bad) != 1 || !strings.Contains(bad[0], "h1") {
		t.Fatalf("a grey P4 whose first knock got D_owner was publishable: %v", bad)
	}
	row.Row.Obs = nil
	if bad := withheldCells(&RunRecord{Rows: []RowRec{row}}); len(bad) != 0 {
		t.Fatalf("all-clear row withheld: %v", bad)
	}
	if bad := withheldCells(&RunRecord{Rows: []RowRec{row}, LaneDisagreements: []string{"F P4: onyx red, local green"}}); len(bad) != 1 {
		t.Fatalf("a demoted red was publishable: %v", bad)
	}
	runs, _ := filepath.Glob(filepath.Join("..", "..", "evidence", "runs", "*-a14", "oracle", "run.json"))
	if len(runs) == 0 {
		t.Fatal("no committed audit-6 runs")
	}
	for _, p := range runs {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		var rec RunRecord
		if err := json.Unmarshal(b, &rec); err != nil {
			t.Fatal(err)
		}
		if bad := withheldCells(&rec); len(bad) != 0 {
			t.Fatalf("%s: %v", p, bad)
		}
	}
}

// TestLaneCheckDisputedBaselineGreysP1: when the onyx owner baseline's effect
// differs from the local plan's, the stranger's green cannot stand on it
// either (Opus r08: P1 stayed green beside a grey P5, a row the registry
// refuses), and Encode refuses such a row before any simulate.
func TestLaneCheckDisputedBaselineGreysP1(t *testing.T) {
	l, err := lane.ByName("onyx")
	if err != nil {
		t.Fatal(err)
	}
	cells := func(effect string) map[string]classify.Cell {
		return map[string]classify.Cell{
			classify.P5: {State: classify.OK, Hashes: []string{"a", "b"}, Effect: []string{effect}},
			classify.P1: {State: classify.Green, Refuser: "tok.F", Hashes: []string{"c"}},
			classify.P3: {State: classify.Green, Refuser: "tok.F", Hashes: []string{"d"}},
			classify.P4: {State: classify.Green, Refuser: "tok.F", Hashes: []string{"e"}},
			classify.P2: {State: classify.Grey, Reason: "msgrun-closed"},
		}
	}
	a := &auditor{l: l, rec: &RunRecord{}, plan: &RunRecord{Lane: "local",
		Rows: []RowRec{{Result: classify.Result{Func: "F", Kind: classify.KindCrossing, Cells: cells("~ x: 1 -> 2")}}}}}
	res := classify.Result{Func: "F", Kind: classify.KindCrossing, Cells: cells("~ x: 1 -> 3")}
	a.laneCheck(&res)
	for _, p := range []string{classify.P5, classify.P1, classify.P3, classify.P4} {
		if res.Cells[p].Token() != "grey:repro-mismatch" {
			t.Fatalf("%s: %s, want grey:repro-mismatch", p, res.Cells[p].Token())
		}
	}
	b, err := os.ReadFile(filepath.Join("..", "..", "evidence", "runs", "onyx-tpwmt6", "tabtoken", "run.json"))
	if err != nil {
		t.Fatal(err)
	}
	var rec RunRecord
	if err := json.Unmarshal(b, &rec); err != nil {
		t.Fatal(err)
	}
	n := 0
	for i, row := range rec.Rows {
		for _, c := range row.Result.Cells {
			if c.State == classify.Green {
				rec.Rows[i].Result.Cells[classify.P5] = classify.Cell{State: classify.Grey, Reason: "repro-mismatch"}
				n++
				break
			}
		}
	}
	if n == 0 {
		t.Fatal("the onyx tabtoken run has no green cell")
	}
	if _, err := Encode(&rec, "seeded", OnyxCommit); err == nil || !strings.Contains(err.Error(), "registry refuses") {
		t.Fatalf("a green beside a grey baseline was encoded: %v", err)
	}
}

// An unreadable run_submitters param stops a local audit; on onyx-1 the P2
// column is msgrun-closed whatever it says (Opus r08).
func TestMsgRunGate(t *testing.T) {
	if msgRunGate("local", "query-error: connection refused") == nil {
		t.Fatal("a local audit went on with an unread MsgRun allowlist")
	}
	if msgRunGate("onyx", "query-error: timeout") == nil {
		t.Fatal("an onyx audit went on with an unread MsgRun allowlist")
	}
	for _, c := range [][2]string{{"local", "[]"}, {"local", "null"}, {"onyx", `["g1aeddlftlfk27ret5rf750d7w5dume3kcsm8r8m"]`}} {
		if err := msgRunGate(c[0], c[1]); err != nil {
			t.Fatalf("%v: %v", c, err)
		}
	}
}
