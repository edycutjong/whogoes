package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/edycutjong/whogoes/internal/classify"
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
