package main

import (
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/edycutjong/whogoes/internal/analyze"
	"github.com/edycutjong/whogoes/internal/classify"
	"github.com/edycutjong/whogoes/internal/gnokey"
	"github.com/edycutjong/whogoes/internal/lane"
)

// OnyxCommit is the gno commit both lanes run (gnodev is built from it).
const OnyxCommit = "296f29ac3a70e2110bdc84c0975aa43625b31132"

// RegistryPath is the registry realm, deployed by wgt-deployer (the curator).
var RegistryPath = "gno.land/r/" + lane.Deployer.Address + "/whogoes"

var personaOrder = []string{classify.P5, classify.P1, classify.P3, classify.P4, classify.P2}

var pkgpathFlag = regexp.MustCompile(`-pkgpath (\S+)`)

func b64(s string) string {
	if s == "" {
		return ""
	}
	return base64.StdEncoding.EncodeToString([]byte(s))
}

// clip keeps a free-text field inside the registry's 240-byte cap, on a rune
// boundary, and drops characters the registry refuses (backtick, control).
func clip(s string) string {
	s = strings.Map(func(r rune) rune {
		if r == '`' || r < 0x20 || r == 0x7f {
			return '\''
		}
		return r
	}, s)
	if len(s) <= 240 {
		return s
	}
	cut := 236
	for cut > 0 && !utf8Start(s[cut]) {
		cut--
	}
	return s[:cut] + "…"
}

func utf8Start(b byte) bool { return b&0xC0 != 0x80 }

// Encode turns one target's run record into a `wgt1` payload for FileAudit.
// The lane field is the chain id, which the registry checks against its own.
func Encode(rec *RunRecord, kind, commit string) (string, error) {
	if rec.Status != "complete" {
		return "", fmt.Errorf("run status is %q: only complete runs are filed", rec.Status)
	}
	if !classify.LatentLane(rec.Lane) && rec.MsgRunOpen {
		// classify greys P2 msgrun-closed on such a lane whatever the param said
		return "", fmt.Errorf("MsgRun is open to wgt-runner on %s: its P2 cells would claim msgrun-closed", rec.ChainID)
	}
	if kind != "seeded" && kind != "self" && kind != "third-party" {
		return "", fmt.Errorf("kind must be seeded, self or third-party")
	}
	chain := rec.ChainID
	// the source field is the path-independent code identity: the sha256 over
	// the .gno files only (gnomod.toml carries the module path and the chain's
	// [addpkg] creator/height, so a hash over it changes with every redeploy)
	src := rec.TargetGnoSHA
	if src == "" {
		return "", fmt.Errorf("run has no target_gno_sha256 (older run format): re-audit; the registry shows the .gno-only hash")
	}
	var b strings.Builder
	fmt.Fprintf(&b, "wgt1|%s|%s|%s|%s|%s|%s\n", rec.Target, kind, src, chain, commit, rec.Run)

	// hash → the pkgpath that tx called (clone, hop or lure); MsgRun → its clone
	called := map[string]string{}
	for _, t := range rec.Txs {
		if t.Hash == "" {
			continue
		}
		if m := pkgpathFlag.FindStringSubmatch(t.Cmd); m != nil {
			called[t.Hash] = m[1]
		} else {
			called[t.Hash] = t.Clone
		}
	}
	seen := map[string]bool{}
	var clones []string
	for _, inv := range rec.Inventory {
		if inv.Role == "clone" && inv.Hash != "" && !seen[inv.Path] {
			seen[inv.Path] = true
			clones = append(clones, inv.Path)
		}
	}
	sort.Strings(clones)
	for _, c := range clones {
		b.WriteString("C|" + c + "\n")
	}
	if rec.Rewrite != nil {
		for _, w := range rec.Rewrite.Edits {
			var line string
			switch w.Kind {
			case "module":
				line = fmt.Sprintf("%s:%d module path → the sandbox clone path", w.File, w.Line)
			case "addpkg-metadata":
				line = fmt.Sprintf("%s:%d chain-added [addpkg] table stripped", w.File, w.Line)
			default:
				to := w.To
				if to == w.From {
					to = "kept"
				}
				line = fmt.Sprintf("%s:%d %s literal %s → %s", w.File, w.Line, w.Kind, short(w.From), short(to))
				if w.Role != "" {
					line += " (" + w.Role + ")"
				}
			}
			b.WriteString("W|" + b64(clip(line)) + "\n")
		}
	}
	sigs := map[string]string{}
	if rec.Analysis != nil {
		// crossing rows and the non-crossing exports that become borrow rows
		// (a2a r08: borrow rows were filed as "F(…)")
		for _, r := range append(append([]analyze.Func{}, rec.Analysis.Rows...), rec.Analysis.OtherExport...) {
			var ps []string
			for _, p := range r.Params {
				ps = append(ps, strings.TrimSpace(p.Name+" "+p.Type))
			}
			sigs[r.Name] = r.Name + "(" + strings.Join(ps, ", ") + ")"
		}
	}
	fixOf := map[string]FixRec{}
	for _, f := range rec.Fix {
		fixOf[f.Func] = f
	}
	for _, row := range rec.Rows {
		res := row.Result
		sig := sigs[res.Func]
		if sig == "" {
			sig = res.Func + "(…)"
		}
		b.WriteString("R|" + res.Func + "|" + b64(clip(sig)) + "\n")
		hasRed := false
		for _, c := range res.Cells {
			if c.State == classify.Red {
				hasRed = true
			}
		}
		for _, p := range personaOrder {
			c, ok := res.Cells[p]
			if !ok {
				return "", fmt.Errorf("%s: no cell for %s", res.Func, p)
			}
			reason := c.Reason
			switch c.State {
			case classify.Green:
				reason = c.Panic
				if reason == "" { // panic(""): the registry needs a reason, and the text was empty
					reason = "(empty panic text)"
				}
			case classify.Blocked:
				reason = c.Reason
				if c.Panic != "" {
					reason += ": " + c.Panic
				}
			}
			var paths []string
			for _, h := range c.Hashes {
				path := called[h]
				if path == "" {
					return "", fmt.Errorf("%s %s: hash %s not in the run's txs", res.Func, p, h)
				}
				paths = append(paths, path)
			}
			if c.State == classify.Red || c.State == classify.Latent {
				// the deployed v1.0.3 registry counts two entries but does not
				// check they differ; our own filings never lean on that (a2a r08)
				if len(c.Hashes) != 2 || c.Hashes[0] == c.Hashes[1] || len(c.Clones) != 2 || c.Clones[0] == c.Clones[1] || c.Clones[0] == "" {
					return "", fmt.Errorf("%s %s: %s needs two different txs on two different fresh clones, got %v on %v", res.Func, p, c.State, c.Hashes, c.Clones)
				}
			}
			lanef := ""
			if len(c.Hashes) > 0 {
				lanef = chain
			}
			class, fix := "", ""
			switch c.State {
			case classify.Red:
				class, fix = res.Class, res.Fix
			case classify.Latent:
				if !hasRed {
					class, fix = res.Class, res.Fix
				}
			case classify.Open, classify.OpenRealm:
				fix = res.Fix
			}
			fmt.Fprintf(&b, "X|%s|%s|%s|%s|%s|%s|%s|%s|%s\n", p, c.State, b64(clip(reason)), c.Refuser, lanef,
				strings.Join(c.Hashes, ","), strings.Join(paths, ","), class, b64(fix))
		}
		// the deployed registry's closeRow, checked before any simulate
		judged := false
		for _, c := range res.Cells {
			judged = judged || c.State == classify.Red || c.State == classify.Green || c.State == classify.Blocked || c.State == classify.Latent
		}
		if judged && (res.Cells[classify.P5].State != classify.OK || res.Cells[classify.P1].State == classify.Open || res.Cells[classify.P3].State == classify.OpenRealm) {
			return "", fmt.Errorf("%s: a red, green, blocked or latent cell without the owner baseline (P5 ok), or on an open row: the registry refuses it", res.Func)
		}
		if o := res.Cells[classify.P5]; o.State == classify.OK {
			for i, e := range o.Effect {
				if i == 8 {
					break
				}
				b.WriteString("E|" + b64(clip(e)) + "\n")
			}
		}
		if f, ok := fixOf[res.Func]; ok && f.Verified {
			for _, p := range personaOrder {
				if o := f.Attacks[p]; o != nil && o.Hash != "" {
					b.WriteString("F|" + o.Hash + "\n")
					break
				}
			}
			if f.Baseline != nil && f.Baseline.Hash != "" {
				b.WriteString("B|" + f.Baseline.Hash + "\n")
			}
		}
	}
	if b.Len() > 64000 || len(rec.Rows) > 32 {
		return "", fmt.Errorf("payload %d bytes / %d rows exceeds the registry's 64 KB / 32 rows (Render runs under the 3B query gas cap): the audit stays in run.json only", b.Len(), len(rec.Rows))
	}
	return b.String(), nil
}

func short(s string) string {
	if len(s) > 14 && strings.HasPrefix(s, "g1") {
		return s[:8] + "…" + s[len(s)-4:]
	}
	return s
}

// FileRecord is what `wgt file` keeps next to the run: the payload's hash, the
// FileAudit receipt and the audit id the registry returned.
type FileRecord struct {
	Schema   string          `json:"schema"`
	Registry string          `json:"registry"`
	Lane     string          `json:"lane"`
	ChainID  string          `json:"chain_id"`
	Kind     string          `json:"kind"`
	Bytes    int             `json:"payload_bytes"`
	AuditID  uint64          `json:"audit_id,omitempty"`
	Receipt  *gnokey.Receipt `json:"receipt,omitempty"`
	At       string          `json:"at"`
}

// withheldCells lists the attack cells that keep a third-party audit private.
func withheldCells(rec *RunRecord) []string {
	var bad []string
	for _, row := range rec.Rows {
		fn := row.Result.Func
		for _, p := range personaOrder {
			if p == classify.P5 {
				continue
			}
			c := row.Result.Cells[p]
			switch {
			case c.State == classify.Red, c.State == classify.Latent, c.State == classify.Open, c.State == classify.OpenRealm:
				bad = append(bad, fn+"/"+p+" "+c.State)
				continue
			case c.State == classify.Grey && strings.HasPrefix(c.Reason, "effect-differs"):
				bad = append(bad, fn+"/"+p+" grey effect-differs")
				continue
			}
			// a state is not enough: a grey repro-mismatch or infra-failure
			// knock keeps the hash of a first try that got the owner's effect
			// (a2a r08)
			for _, o := range row.Row.Obs[p] {
				if o != nil && o.OK && o.Changed && (o.EqOwner || p == classify.P1 && o.EqOwnerAsCaller) {
					bad = append(bad, fn+"/"+p+" "+c.Token()+": tx "+o.Hash+" got the owner's effect")
					break
				}
			}
		}
	}
	// a red the two lanes disagreed on is demoted to grey with both hashes
	for _, d := range rec.LaneDisagreements {
		bad = append(bad, "lane disagreement: "+d)
	}
	return bad
}

// uintData is FileAudit's return line, "(<id> uint64)" on a line of its own
// (gnokey prints the call's results before OK!); the payload in the echoed
// command line is base64 and charset-checked, so it never holds one.
var uintData = regexp.MustCompile(`(?m)^\((\d+) uint64\)\s*$`)

// fileKind is the ledger tag of a filing. The target decides it: the registry
// is "self", a realm under our own namespaces "seeded", anything else
// "third-party". The registry cannot tell whose realm it is, so --kind may only
// restate that answer: a third-party realm filed as "seeded" would be listed
// as our own sample (a2a r08).
func fileKind(target, flagKind string) (string, error) {
	k := "third-party"
	switch {
	case target == RegistryPath:
		k = "self"
	case lane.Owned(target):
		k = "seeded"
	}
	if flagKind != "" && flagKind != k {
		return "", fmt.Errorf("--kind %s does not match %s, which is %s", flagKind, target, k)
	}
	return k, nil
}

func cmdFile(args []string) error {
	fs := flag.NewFlagSet("file", flag.ExitOnError)
	kind := fs.String("kind", "", "seeded | self | third-party: optional, must match the target (seeded = our namespaces, self = the registry)")
	laneName := fs.String("lane", "local", "local | onyx | mirror — must be the run's lane")
	keyName := fs.String("key", lane.Deployer.Name, "signing key (wgt-deployer = curator)")
	only := fs.Bool("payload-only", false, "write payload.wgt1 and stop")
	check := fs.Bool("check", false, "run the rule-5 gate only (exit 0 = this run may be published) and stop")
	pos, err := parse(fs, args)
	if err != nil || len(pos) != 1 {
		return fmt.Errorf("usage: wgt file <run-dir/target> [--lane local] [--kind K] [--key NAME] [--payload-only]")
	}
	dir := pos[0]
	var rec RunRecord
	b, err := os.ReadFile(filepath.Join(dir, "run.json"))
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, &rec); err != nil {
		return err
	}
	l, err := lane.ByName(*laneName)
	if err != nil {
		return err
	}
	if rec.Lane != l.Name {
		return fmt.Errorf("run lane %s ≠ --lane %s: a hash is only ever filed on its own lane", rec.Lane, l.Name)
	}
	// The payload's lane field is rec.ChainID and the registry panics unless it
	// equals runtime.ChainID(): a run recorded before a testnet reset (same lane
	// name, new chain id) is refused here instead of on chain.
	if rec.ChainID != l.ChainID {
		return fmt.Errorf("run chain %q ≠ lane %s chain %q: re-audit on %s; the registry rejects a payload from another chain", rec.ChainID, l.Name, l.ChainID, l.ChainID)
	}
	k, err := fileKind(rec.Target, *kind)
	if err != nil {
		return err
	}
	// Rule 5: a third-party realm's audit is filed only once A14 clears it, and
	// only while this run is still all-clear (no red, latent, open, open-realm or
	// effect-differs cell): the list names a realm, the run must still earn it.
	if !lane.Owned(rec.Target) && (!*only || *check) {
		if !a14Cleared(repoRoot(), rec.Target) {
			return fmt.Errorf("%s is not ours and not in evidence/a14-cleared.txt: refusing to publish (rule 5)", rec.Target)
		}
		if rec.Status != "complete" || len(rec.Rows) == 0 {
			return fmt.Errorf("%s: run status %q with %d rows; only a complete run is published (rule 5)", rec.Target, rec.Status, len(rec.Rows))
		}
		if bad := withheldCells(&rec); len(bad) > 0 {
			return fmt.Errorf("%s: this run has %s; a third-party finding is published only after its author is told (rule 5)", rec.Target, strings.Join(bad, ", "))
		}
	}
	if *check {
		fmt.Printf("rule-5 gate: %s may be published\n", rec.Target)
		return nil
	}
	payload, err := Encode(&rec, k, OnyxCommit)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "payload.wgt1"), []byte(payload), 0o644); err != nil {
		return err
	}
	fmt.Printf("payload %d bytes, %d lines → %s\n", len(payload), strings.Count(payload, "\n"), filepath.Join(dir, "payload.wgt1"))
	if *only {
		return nil
	}
	var key lane.Key
	for _, x := range lane.All {
		if x.Name == *keyName {
			key = x
		}
	}
	if key.Name == "" {
		return fmt.Errorf("unknown key %s", *keyName)
	}
	c := gnokey.New(l)
	// measured on the local lane: FileAudit costs ≈ 27k gas per payload byte
	// (2.0 KB → 61M, 6.6 KB → 178M); the fee is charged on gas-wanted, so size it
	// to the payload with 1.5× headroom instead of a flat ceiling
	gas := int64(len(payload))*40_000 + 20_000_000
	// simulated first: a payload the registry would reject is never broadcast
	// (no failed public tx, no fee), and no filed-<lane> receipt is written
	r, err := c.CallChecked(key, RegistryPath, "FileAudit", gas, payload)
	if err != nil && r.Hash == "" {
		return fmt.Errorf("FileAudit refused in simulation, nothing broadcast: %v", err)
	}
	fr := FileRecord{Schema: "wgt.file/1", Registry: RegistryPath, Lane: l.Name, ChainID: l.ChainID, Kind: k,
		Bytes: len(payload), Receipt: &r, At: time.Now().UTC().Format(time.RFC3339)}
	// filed-<lane> is written only for a filing that landed; a broadcast that
	// failed in the block keeps its receipt as file-failed-<lane> (a2a r08)
	name := "filed-"
	if err != nil || !r.OK {
		name = "file-failed-"
	} else if m := uintData.FindAllStringSubmatch(r.Raw, -1); len(m) == 1 {
		fr.AuditID, _ = strconv.ParseUint(m[0][1], 10, 64)
	}
	out := filepath.Join(dir, name+l.Name+".json")
	if werr := writeJSON(out, fr); werr != nil {
		return werr
	}
	_ = os.WriteFile(filepath.Join(dir, name+l.Name+".txt"), []byte(r.Raw), 0o644)
	if err != nil || !r.OK {
		return fmt.Errorf("FileAudit failed (receipt kept as %s): %v %s %s", out, err, r.PanicMsg, r.ErrorData)
	}
	if fr.AuditID == 0 {
		return fmt.Errorf("FileAudit landed (%s at %d) but its receipt has no single \"(<id> uint64)\" line: read the id from the registry", r.Hash, r.Height)
	}
	fmt.Printf("filed audit %d · %s · height %d · gas %d\n", fr.AuditID, r.Hash, r.Height, r.GasUsed)
	return nil
}
