package main

// wgt audit: clone → probe as five personas → classify, one fresh clone per
// cell (local lane), every red/latent re-run on a second fresh clone, every
// owner baseline run twice. Writes run.json + matrix.tsv + one raw receipt per tx.

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/edycutjong/whogoes/internal/analyze"
	"github.com/edycutjong/whogoes/internal/bech32"
	"github.com/edycutjong/whogoes/internal/classify"
	"github.com/edycutjong/whogoes/internal/fetch"
	"github.com/edycutjong/whogoes/internal/fingerprint"
	"github.com/edycutjong/whogoes/internal/gnokey"
	"github.com/edycutjong/whogoes/internal/lane"
	"github.com/edycutjong/whogoes/internal/probe"
	"github.com/edycutjong/whogoes/internal/refusal"
	"github.com/edycutjong/whogoes/internal/rewrite"
)

const (
	callGas   = 30_000_000
	addpkgGas = 50_000_000
)

type Inv struct {
	N        int     `json:"n"`
	Path     string  `json:"path"`
	Role     string  `json:"role"` // clone | hop | lure | run
	For      string  `json:"for"`  // "<Func> <persona> #<attempt>"
	Signer   string  `json:"signer"`
	Hash     string  `json:"tx_hash,omitempty"`
	Height   int64   `json:"height,omitempty"`
	GasUsed  int64   `json:"gas_used,omitempty"`
	Storage  int64   `json:"storage_delta_bytes,omitempty"`
	LiveS    float64 `json:"live_after_s,omitempty"`
	CloneSHA string  `json:"source_sha256,omitempty"`
	Gen      string  `json:"generated,omitempty"` // generated source dir, relative to the run dir
}

type TxRec struct {
	Seq     int    `json:"seq"`
	Func    string `json:"func"`
	Persona string `json:"persona"`
	Attempt int    `json:"attempt"`
	Clone   string `json:"clone"`
	Via     string `json:"via,omitempty"`
	gnokey.Receipt
	Raw string `json:"raw_file"`
}

type RowRec struct {
	Row    classify.Row    `json:"observed"`
	Result classify.Result `json:"result"`
	Args   []probe.Arg     `json:"args,omitempty"`
}

type RunRecord struct {
	Schema    string `json:"schema"`
	Lane      string `json:"lane"`
	ChainID   string `json:"chain_id"`
	Run       string `json:"run"`
	Target    string `json:"target"`
	TargetSHA string `json:"target_source_sha256"`
	// TargetGnoSHA hashes only the .gno files: the chain appends its own
	// [addpkg] table (creator, height) to gnomod.toml, so lanes differ there.
	TargetGnoSHA  string                    `json:"target_gno_sha256"`
	Package       string                    `json:"package"`
	Started       string                    `json:"started"`
	Finished      string                    `json:"finished,omitempty"`
	Status        string                    `json:"status"` // complete | grey:<reason>
	Reason        string                    `json:"reason,omitempty"`
	MsgRunOpen    bool                      `json:"msgrun_open"`
	RunSubmitters string                    `json:"run_submitters"`
	Rewrite       *rewrite.Result           `json:"rewrite"`
	Analysis      *analyze.Report           `json:"analysis"`
	Sites         []refusal.Site            `json:"refusal_sites"`
	PkgSites      map[string][]refusal.Site `json:"imported_p_refusal_sites,omitempty"`
	Identities    map[string]string         `json:"identity_set"`
	S0            *fingerprint.State        `json:"s0_first_clone,omitempty"`
	Inventory     []Inv                     `json:"inventory"`
	Txs           []TxRec                   `json:"txs"`
	Rows          []RowRec                  `json:"rows"`
	Repro         []Repro                   `json:"repro"`
	Fix           []FixRec                  `json:"fix,omitempty"`
	Verdict       string                    `json:"verdict"`
	// Planner (runs driven by --plan): the local run it followed, the shared
	// refusal clones, divergences, cells that disagreed with the local lane.
	PlanFrom          string   `json:"plan_from,omitempty"`
	Shared            []string `json:"shared_clones,omitempty"`
	Divergences       []string `json:"divergences,omitempty"`
	LaneDisagreements []string `json:"lane_disagreements,omitempty"`
	Budget            []Budget `json:"budget,omitempty"`
	Resumed           []string `json:"resumed_at,omitempty"`
	RowsPlanned       int      `json:"rows_planned"`
	// the wgt build that decided the cells: module version and vcs revision,
	// "+dirty" for an uncommitted tree (a2a r08; runs before it lack it)
	Tool string `json:"wgt_build,omitempty"`
}

// toolBuild names the running binary's source: the release's module version
// for `go install …@v1.0.x`, the commit for a build in a clone.
func toolBuild() string {
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return "unknown"
	}
	rev, dirty := "", ""
	for _, s := range bi.Settings {
		switch {
		case s.Key == "vcs.revision":
			rev = s.Value
		case s.Key == "vcs.modified" && s.Value == "true":
			dirty = "+dirty"
		}
	}
	if rev == "" {
		return bi.Main.Version + " (no vcs stamp)"
	}
	return bi.Main.Version + " " + rev + dirty
}

type Repro struct {
	Func    string   `json:"func"`
	Persona string   `json:"persona"`
	State   string   `json:"state"`
	Hashes  []string `json:"tx_hashes"`
	Clones  []string `json:"clones"`
	Same    bool     `json:"effect_equal_to_D_owner_both"`
}

type auditor struct {
	src         *gnokey.Client // where the target's source is read from (default: the audit lane)
	c           *gnokey.Client
	l           lane.Lane
	run, dir    string
	target      string
	pkg         *fetch.Package
	rep         *analyze.Report
	sites       []refusal.Site
	prevRewrite *rewrite.Result            // the --resume checkpoint's rewrite, compared with this run's
	fed         map[string]map[string]bool // crossing function → helpers it passes a sender-chosen value (refusal.SenderFed)
	psites      map[string][]refusal.Site
	adminLit    string
	n, seq      int
	rec         *RunRecord
	getters     []analyze.Func
	byst        []string
	partial     bool
	genSeq      int
	// plan: the finished local run of the same target (Onyx cell planner).
	plan *RunRecord
	// shared: the clone that takes the cells the local lane saw refused.
	shared      *box
	sharedExtra int
	failStreak  int
	infraRows   int
	sharedFails int
	// override rewrites a fresh clone's files before deploy (A10 fix check).
	override func(map[string]string) (map[string]string, error)
}

func cmdAudit(args []string) error {
	fs := flag.NewFlagSet("audit", flag.ExitOnError)
	laneName := fs.String("lane", "local", "local|onyx")
	run := fs.String("run", "", "run id ([a-z0-9]+; default base36 unix time)")
	adminLit := fs.String("admin-literal", "", "admin address literal when the source has several")
	out := fs.String("out", "", "run directory (default <repo>/evidence/runs/<lane>-<run>/<package>)")
	public := fs.Bool("public", false, "A14-cleared third-party realm only")
	noFix := fs.Bool("no-fix", false, "skip the A10 fix check")
	resume := fs.Bool("resume", false, "continue the run in --out from its last finished row (same --run id), without redeploying finished cells")
	srcLane := fs.String("source", "", "lane to READ the target's source from (default: the audit lane); a third-party realm on the local lane: onyx (vm/qfile only, no tx)")
	planDir := fs.String("plan", "", "finished local run dir of the same target (required on onyx): refusal cells share one clone, gas = local × 1.5")
	pos, err := parse(fs, args)
	if err != nil || len(pos) != 1 {
		usage()
	}
	l, err := lane.ByName(*laneName)
	if err != nil {
		return err
	}
	if l.Name != "local" && *planDir == "" {
		return errors.New("onyx lane needs --plan <finished local run dir of this target> (the local lane typechecks every clone and decides which cells share a clone)")
	}
	if *run == "" {
		*run = strconv.FormatInt(time.Now().Unix(), 36)
	}
	for _, ch := range *run {
		if !(ch >= 'a' && ch <= 'z' || ch >= '0' && ch <= '9') {
			return fmt.Errorf("run id %q: only [a-z0-9]", *run)
		}
	}
	a := &auditor{c: gnokey.New(l), l: l, run: *run, target: pos[0], adminLit: *adminLit}
	a.src = a.c
	if *srcLane != "" {
		sl, err := lane.ByName(*srcLane)
		if err != nil {
			return err
		}
		a.src = gnokey.New(sl) // reads only: qfile/qfuncs; every tx stays on the audit lane
	}
	a.pkg, err = fetch.Fetch(a.src, a.target)
	if err != nil {
		return err
	}
	if a.rep, err = analyze.Analyze(a.pkg.Files); err != nil {
		return err
	}
	owned := lane.Owned(a.target)
	root := repoRoot()
	if *out == "" {
		if !owned {
			return fmt.Errorf("%s is not ours: pass --out <kitchen dir> (rule 5)", a.target)
		}
		if root == "" {
			return fmt.Errorf("run from inside the repo or pass --out")
		}
		*out = filepath.Join(root, "evidence", "runs", l.Name+"-"+*run, a.rep.Package)
	}
	if *public && (owned || root == "" || !a14Cleared(root, a.target)) {
		return fmt.Errorf("--public is only for a third-party realm listed in evidence/a14-cleared.txt")
	}
	if !owned && !*public && inRepo(*out) {
		return fmt.Errorf("refusing to write a third-party run under the public repo (%s); use a kitchen dir", *out)
	}
	if !owned && l.Name != "local" && !(*public && a14Cleared(root, a.target)) {
		// rule 5: a public clone of a stranger's code would publish the finding
		return fmt.Errorf("refusing a %s clone of a third-party realm without --public (A14)", l.Name)
	}
	a.dir = *out
	if err := os.MkdirAll(filepath.Join(a.dir, "raw"), 0o755); err != nil {
		return err
	}
	if a.sites, err = refusal.Sites(a.pkg.Files); err != nil {
		return err
	}
	if a.fed, err = refusal.SenderFed(a.pkg.Files); err != nil {
		return err
	}
	a.rec = &RunRecord{Schema: "wgt.run/1", Lane: l.Name, ChainID: l.ChainID, Run: *run, Target: a.target,
		TargetSHA: a.pkg.SHA, TargetGnoSHA: fetch.SourceSHA(fetch.GnoFiles(a.pkg.Files)), Package: a.rep.Package, Started: now(), Analysis: a.rep, Sites: a.sites,
		PkgSites: map[string][]refusal.Site{}}
	a.psites = a.rec.PkgSites
	for _, im := range a.rep.Imports {
		if strings.HasPrefix(im.Path, "gno.land/p/") {
			p, err := fetch.Fetch(a.src, im.Path)
			if err != nil {
				return fmt.Errorf("imported %s: %w", im.Path, err)
			}
			if a.psites[im.Path], err = refusal.Sites(fetch.GnoFiles(p.Files)); err != nil {
				return err
			}
		}
	}
	a.rec.RunSubmitters, a.rec.MsgRunOpen = a.msgRunOpen()
	if err := msgRunGate(l.Name, a.rec.RunSubmitters); err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(a.dir, "run.json")); err == nil && !*resume {
		return fmt.Errorf("%s already holds a run.json: pass --resume to continue it, or a new --out/--run", a.dir)
	}
	if *resume {
		if err := a.resume(); err != nil {
			return fmt.Errorf("--resume: %w", err)
		}
	}
	if *planDir != "" {
		a.plan = &RunRecord{}
		b, err := os.ReadFile(filepath.Join(*planDir, "run.json"))
		if err != nil {
			return err
		}
		if err := json.Unmarshal(b, a.plan); err != nil {
			return err
		}
		switch {
		case a.plan.Lane != "local" || a.plan.Status != "complete":
			return fmt.Errorf("--plan must be a complete local run (got %s %s)", a.plan.Lane, a.plan.Status)
		case a.plan.TargetGnoSHA == "" || a.plan.TargetGnoSHA != a.rec.TargetGnoSHA:
			return fmt.Errorf("--plan was run on different .gno source (%q, now %s): re-run the local audit", a.plan.TargetGnoSHA, a.rec.TargetGnoSHA)
		}
		if !owned {
			// rule 5 before any public tx: a third-party clone goes to a public
			// lane only when its local plan (same source sha) is all-clear
			bad := withheldCells(a.plan)
			for _, r := range a.plan.Rows { // a cell the plan never judged would be judged first in public (a2a r08)
				for _, p := range classify.Personas {
					if c := r.Result.Cells[p]; unjudged(c) || c.Reason == "repro-mismatch" {
						bad = append(bad, r.Result.Func+"/"+p+" "+c.Token())
					}
				}
			}
			if len(bad) > 0 || len(a.plan.Rows) == 0 {
				return fmt.Errorf("%s: the local plan is not all-clear (%s); no public clone (rule 5)", a.target, strings.Join(bad, ", "))
			}
		}
		a.rec.PlanFrom = a.plan.Lane + "-" + a.plan.Run
		if a.rec.Budget, err = a.budget(); err != nil {
			a.rec.Status, a.rec.Reason = "aborted", err.Error()
			a.rec.Verdict = "ABORTED before any tx: " + err.Error()
			a.write()
			return err
		}
	}
	err = a.audit(!*noFix)
	a.rec.Finished = now()
	if werr := a.write(); werr != nil && err == nil {
		err = werr
	}
	if err == nil {
		fmt.Printf("%s\t%s\t%d txs\t%s\n", a.rec.Status, a.target, len(a.rec.Txs), a.dir)
	}
	return err
}

func now() string { return time.Now().UTC().Format(time.RFC3339) }

func (a *auditor) msgRunOpen() (string, bool) {
	out, err := a.c.Query("params/vm:p:run_submitters", "")
	if err != nil {
		return "query-error: " + err.Error(), false
	}
	out = strings.TrimSpace(out)
	if out == "null" || out == "" || out == "[]" {
		return out, true // no allowlist: anyone may MsgRun
	}
	return out, strings.Contains(out, lane.Runner.Address)
}

// msgRunGate: an unreadable run_submitters param stops the audit before any
// tx. Reading the failure as "closed" would grey the whole P2 column with
// msgrun-closed, a claim about the chain nobody read (a2a r08).
func msgRunGate(laneName, submitters string) error {
	if strings.HasPrefix(submitters, "query-error: ") {
		return fmt.Errorf("cannot read params/vm:p:run_submitters on the %s lane (%s): the MsgRun column would be a guess; is gnodev up?", laneName, strings.TrimPrefix(submitters, "query-error: "))
	}
	return nil
}

// cloneBase is the parent path of clone n; the helpers sit beside it.
func (a *auditor) cloneBase(n int) string {
	return fmt.Sprintf("gno.land/r/%s/w%sx%d", lane.Owner.Address, a.run, n)
}
func (a *auditor) clonePath(n int) string { return a.cloneBase(n) + "/" + a.rep.Package }
func (a *auditor) helperPath(n int, role string) string {
	k := lane.Hopper
	if role == "lure" {
		k = lane.Attacker
	}
	return fmt.Sprintf("gno.land/r/%s/w%sx%d/%s", k.Address, a.run, n, probe.HelperPkg(a.rep.Package, role))
}

func (a *auditor) norm(n int) map[string]string {
	m := map[string]string{a.clonePath(n): "$CLONE", bech32.RealmAddress(a.clonePath(n)): "$CLONE_ADDR",
		fingerprint.PkgIDHex(a.clonePath(n)): "$CLONE_PKG"}
	for _, role := range []string{"hop", "lure"} {
		p := a.helperPath(n, role)
		tok := "$" + strings.ToUpper(role)
		m[p], m[bech32.RealmAddress(p)], m[fingerprint.PkgIDHex(p)] = tok, tok+"_ADDR", tok+"_PKG"
	}
	return m
}

func (a *auditor) spec(n int) fingerprint.Spec {
	ids := []string{lane.Owner.Address, lane.Stranger.Address, lane.Attacker.Address, lane.Runner.Address,
		bech32.RealmAddress(a.helperPath(n, "hop")), bech32.RealmAddress(a.helperPath(n, "lure"))}
	ids = append(ids, a.byst...)
	return fingerprint.Spec{Path: a.clonePath(n), HasRender: a.rep.HasRender && len(a.rep.RenderExt) == 0,
		Getters: a.getters, IDs: ids, Norm: a.norm(n)}
}

func (a *auditor) audit(fix bool) error {
	rec := a.rec
	rw, err := rewrite.Clone(a.pkg.Files, a.cloneBase(1), lane.Owner.Address, a.adminLit)
	if err != nil {
		return err
	}
	rec.Rewrite = rw
	if a.prevRewrite != nil {
		was, _ := json.Marshal(a.prevRewrite)
		now, _ := json.Marshal(rw)
		if string(was) != string(now) {
			return fmt.Errorf("--resume: the checkpoint's clones were rewritten differently (another --admin-literal or wgt version): start a new --run")
		}
	}
	os.WriteFile(filepath.Join(a.dir, "clone.diff"), []byte(rewrite.Diff(rw, a.target, a.clonePath(1))), 0o644)
	switch {
	case rw.Ambiguous:
		return a.greyAudit("ambiguous-identity", fmt.Sprintf("%d address literals, no admin literal (pass --admin-literal)", len(rw.Literals)))
	case len(a.rep.InitExt) > 0:
		return a.greyAudit("external-realm", "init reaches "+strings.Join(a.rep.InitExt, ", ")+": the clone is never deployed")
	case len(a.rep.RenderExt) > 0:
		return a.greyAudit("external-realm", "Render reaches "+strings.Join(a.rep.RenderExt, ", "))
	}
	for _, l := range rw.Literals {
		if l != rw.AdminLiteral {
			a.byst = append(a.byst, rewrite.Bystander(l))
		}
	}
	if len(rw.Literals) == 1 {
		a.byst = nil // the single literal became the owner
	}
	if len(a.byst) > fingerprint.MaxBystanders {
		a.byst, a.partial = a.byst[:fingerprint.MaxBystanders], true
	}
	addrGetter := false
	for _, g := range a.rep.Getters {
		if len(g.External) == 0 {
			a.getters = append(a.getters, g)
			addrGetter = addrGetter || len(g.Params) == 1
		}
	}
	a.partial = a.partial && addrGetter // the cap matters only where address getters are read
	rec.Identities = map[string]string{"owner": lane.Owner.Address, "stranger": lane.Stranger.Address,
		"attacker": lane.Attacker.Address, "runner": lane.Runner.Address, "hop": "$HOP_ADDR (per clone)", "lure": "$LURE_ADDR (per clone)"}
	for i, b := range a.byst {
		rec.Identities[fmt.Sprintf("bystander-%d", i+1)] = b
	}

	type rowPlan struct {
		f        analyze.Func
		kind     string
		reason   string
		crossing bool
		args     []probe.Arg
	}
	var plan []rowPlan
	for _, f := range a.rep.Rows {
		p := rowPlan{f: f, kind: classify.KindCrossing, crossing: true}
		if len(f.External) > 0 {
			p.kind, p.reason = classify.KindExternal, "reaches "+strings.Join(f.External, ", ")
		} else if args, bad, ok := probe.Args(f, true); !ok {
			p.kind, p.reason = classify.KindArgType, "cannot fill a "+bad
		} else {
			p.args = args
		}
		plan = append(plan, p)
	}
	for _, f := range a.rep.OtherExport {
		if !f.Writes {
			continue // writes nothing: neither a row nor probed
		}
		p := rowPlan{f: f, kind: classify.KindBorrow}
		if len(f.External) > 0 {
			p.kind, p.reason = classify.KindExternal, "reaches "+strings.Join(f.External, ", ")
		} else if args, bad, ok := probe.Args(f, false); !ok {
			p.kind, p.reason = classify.KindArgType, "cannot fill a "+bad
		} else {
			p.args = args
		}
		plan = append(plan, p)
	}
	sort.SliceStable(plan, func(i, j int) bool {
		if plan[i].f.File != plan[j].f.File {
			return plan[i].f.File < plan[j].f.File
		}
		return plan[i].f.Line < plan[j].f.Line
	})

	var allCalls []probe.Call
	for _, p := range plan {
		if p.kind == classify.KindCrossing || p.kind == classify.KindBorrow {
			allCalls = append(allCalls, probe.Call{Func: p.f.Name, Crossing: p.crossing, Args: p.args})
		}
	}
	rec.RowsPlanned = len(plan)
	rec.Tool = toolBuild()
	runOK := rec.MsgRunOpen && classify.LatentLane(a.l.Name) // P2 txs only where latent can be filed
	done := map[string]bool{}
	for _, r := range rec.Rows { // --resume: rows already finished
		done[r.Result.Func] = true
	}
	for _, p := range plan {
		if done[p.f.Name] {
			continue
		}
		if why := a.preflightRow(); why != "" {
			rec.Status, rec.Reason = "aborted", why
			rec.Verdict = fmt.Sprintf("ABORTED after %d/%d rows: ", len(rec.Rows), len(plan)) + verdict(rec.Rows)
			return fmt.Errorf("%s: aborted before %s: %s (re-run with --resume)", a.target, p.f.Name, why)
		}
		row := classify.Row{Func: p.f.Name, Kind: p.kind, Reason: p.reason, Obs: map[string][]*classify.Obs{},
			MsgRunOpen: rec.MsgRunOpen, Lane: a.l.Name}
		call := probe.Call{Func: p.f.Name, Crossing: p.crossing, Args: p.args}
		var dOwner []string
		cell := func(persona string, attempt int) *classify.Obs {
			var o *classify.Obs
			if attempt == 1 && a.sharedOK(p.f.Name, persona) {
				o = a.sharedProbe(p.f, call, persona, attempt, dOwner, allCalls)
			} else {
				o = a.cell(p.f, call, persona, attempt, dOwner)
			}
			row.Obs[persona] = append(row.Obs[persona], o)
			return o
		}
		switch p.kind {
		case classify.KindCrossing:
			b := cell(classify.P5, 1)
			if strings.HasPrefix(b.Infra, "clone-failed") && len(rec.Txs) == 0 {
				if a.l.Name != "local" && a.plan != nil { // the plan typechecked it: this is the lane, not the target
					rec.Status, rec.Reason = "aborted", b.Infra
					rec.Verdict = "ABORTED before any tx: " + b.Infra
					return fmt.Errorf("%s: aborted: %s (re-run with --resume)", a.target, b.Infra)
				}
				return a.greyAudit("clone-failed", b.Infra) // the clone itself never typechecked or went live
			}
			if b.OK && b.Changed && !b.Unstable && !b.Partial && b.Infra == "" {
				dOwner = b.Diff
				b2 := cell(classify.P5, 2)
				s := &classify.Obs{}
				if b2.OK && b2.EqOwner && !b2.Unstable && b2.Infra == "" { // D_owner reproduced: go on
					s = cell(classify.P1, 1)
				}
				// the impostors knock when the stranger's direct call did not get
				// the owner's exact D_owner: refused by the clone (at a named site
				// or not), through without the owner's effect, or the owner's
				// effect only for themselves (a caller-keyed writer, where only
				// the lure tells cur.Previous() from OriginCaller). One predicate
				// with the classifier's P1 rule (a2a r08)
				if classify.ImpostorsKnock(s) {
					personas := []string{classify.P3, classify.P4}
					if runOK {
						personas = append(personas, classify.P2)
					}
					for _, pp := range personas {
						if classify.RedCandidate(cell(pp, 1)) {
							cell(pp, 2) // twice from clean: a second fresh clone
						}
					}
				}
			}
		case classify.KindBorrow:
			cell(classify.P1, 1) // users cannot MsgCall it: the refusal hash is kept
			cell(classify.P3, 1)
			if runOK {
				cell(classify.P2, 1) // evidence only (the cell is skip)
			}
		}
		allInfra, any := true, false
		for _, obs := range row.Obs {
			for _, o := range obs {
				any = true
				allInfra = allInfra && classify.LaneFault(o)
			}
		}
		if any && allInfra {
			a.infraRows++
		} else if any {
			a.infraRows = 0
		}
		if a.l.Name != "local" && (a.failStreak >= 3 || a.infraRows >= 3) {
			rec.Status, rec.Reason = "aborted", fmt.Sprintf("%d consecutive deploy failures / %d unjudged rows at %s", a.failStreak, a.infraRows, p.f.Name)
			rec.Verdict = fmt.Sprintf("ABORTED after %d/%d rows: ", len(rec.Rows), len(plan)) + verdict(rec.Rows)
			return fmt.Errorf("%s: aborted during %s: %s (fix the lane, then re-run with --resume)", a.target, p.f.Name, rec.Reason)
		}
		res := classify.Classify(row)
		a.laneCheck(&res)
		rec.Rows = append(rec.Rows, RowRec{Row: row, Result: res, Args: p.args})
		for _, pp := range classify.Personas {
			c := res.Cells[pp]
			if c.State == classify.Red || c.State == classify.Latent || len(row.Obs[pp]) > 1 && pp != classify.P5 {
				obs := row.Obs[pp]
				r := Repro{Func: p.f.Name, Persona: pp, State: c.Token(), Same: c.State == classify.Red || c.State == classify.Latent}
				for _, o := range obs {
					r.Hashes, r.Clones = append(r.Hashes, o.Hash), append(r.Clones, o.Clone)
				}
				rec.Repro = append(rec.Repro, r)
			}
		}
		if fix && len(res.RedSet) > 0 {
			rec.Fix = append(rec.Fix, a.fixCheck(p.f, call, res, dOwner))
		}
		a.write() // checkpoint after every row
	}
	rec.Status = "complete"
	rec.Verdict = verdict(rec.Rows)
	return nil
}

func (a *auditor) greyAudit(reason, why string) error {
	a.rec.Status, a.rec.Reason = "grey:"+reason, why
	a.rec.Verdict = "not reproducible in sandbox: " + reason
	return nil
}

// deploy addpkgs files at path signed by key and waits until live.
func (a *auditor) deploy(key lane.Key, role, path, forWhat string, files map[string]string) (Inv, error) {
	if !lane.Owned(path) {
		return Inv{}, fmt.Errorf("refusing to deploy outside our six namespaces: %s", path)
	}
	a.n2()
	inv := Inv{N: a.n, Path: path, Role: role, For: forWhat, Signer: key.Name}
	gen := filepath.Join("gen", fmt.Sprintf("%03d-%s", a.n, role))
	dir := filepath.Join(a.dir, gen)
	if err := fetch.WriteDir(dir, files); err != nil {
		return inv, err
	}
	// keep the source of the first clone, every helper, and every FIXED clone
	// (A10: the source behind each "fix verified" hash must be re-derivable)
	keep := role != "clone" || a.n <= 1 || a.override != nil
	if keep {
		inv.Gen = gen
	}
	inv.CloneSHA = fetch.SourceSHA(files)
	if a.l.Name != "local" {
		// typecheck on gnodev first: a package that fails on Onyx is parked
		// inert forever and its storage is still paid
		tr, err := gnokey.New(lane.Local).AddPkg(key, dir, path, sizedAddpkgGas(files))
		a.scrub(&tr)
		a.saveRaw("typecheck-local-"+role, tr)
		if err != nil || !tr.OK {
			a.rec.Inventory = append(a.rec.Inventory, inv)
			return inv, fmt.Errorf("local typecheck of %s failed: %s", path, firstNonEmpty(tr.ErrorData, errString(err)))
		}
	}
	size := 0
	for _, src := range files {
		size += len(src)
	}
	r, err := a.c.AddPkg(key, dir, path, a.addpkgGasFor(role, size))
	a.scrub(&r)
	a.saveRaw(fmt.Sprintf("addpkg-%s", role), r)
	inv.Hash, inv.Height, inv.GasUsed, inv.Storage = r.Hash, r.Height, r.GasUsed, r.StorageDelta
	if !keep {
		os.RemoveAll(dir) // an unmodified clone: identical to the first except the module line (sha kept)
	}
	if err != nil || !r.OK {
		a.failStreak++
		a.rec.Inventory = append(a.rec.Inventory, inv)
		return inv, fmt.Errorf("addpkg %s: %s", path, firstNonEmpty(r.ErrorData, errString(err)))
	}
	timeout := 20 * time.Second
	if a.l.Name != "local" {
		timeout = 5 * time.Minute // Onyx parks new code as inert until its oracle enables it
	}
	_, waited, err := a.c.WaitLive(path, timeout)
	inv.LiveS = waited
	a.rec.Inventory = append(a.rec.Inventory, inv)
	if err != nil {
		a.failStreak++
	} else {
		a.failStreak = 0
	}
	return inv, err
}

func (a *auditor) n2() { a.n++ }

// scrub makes local paths in a receipt repo-relative (gnokey already turned
// $HOME into ~): no checkout path ever lands in evidence.
func (a *auditor) scrub(r *gnokey.Receipt) {
	root := repoRoot()
	if root == "" {
		root = a.dir
	}
	home, _ := os.UserHomeDir()
	for _, from := range []string{root, "~" + strings.TrimPrefix(root, home)} {
		if home != "" && from != "" {
			r.Raw = strings.ReplaceAll(r.Raw, from+"/", "")
			r.Cmd = strings.ReplaceAll(r.Cmd, from+"/", "")
		}
	}
}

func (a *auditor) saveRaw(tag string, r gnokey.Receipt) string {
	a.seq++
	name := filepath.Join("raw", fmt.Sprintf("%03d-%s.txt", a.seq, tag))
	if err := os.WriteFile(filepath.Join(a.dir, name), []byte(r.Raw), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "wgt: raw receipt %s not saved: %v\n", name, err)
		return "" // never point a TxRec at a file that does not exist
	}
	return name
}

// box is one deployed clone with its helper realms and its S0.
type box struct {
	n          int
	clone, hop string
	lure       string
	spec       fingerprint.Spec
	s0         fingerprint.State
	drop       map[string]bool
	volatile   []string // getters that moved with no tx: dropped from every diff, listed in run.json
	infra      string
}

// prepare deploys a fresh clone (+ the helpers the roles need, forwarding
// calls) and reads S0 twice.
func (a *auditor) prepare(roles []string, calls []probe.Call, label string) *box {
	b := &box{}
	rw, err := rewrite.Clone(a.pkg.Files, a.cloneBase(a.n+1), lane.Owner.Address, a.adminLit)
	if err != nil {
		b.infra = "rewrite: " + err.Error()
		return b
	}
	b.n = a.n + 1
	b.clone = a.clonePath(b.n)
	files := rw.Files
	if a.override != nil {
		if files, err = a.override(files); err != nil {
			b.infra = "fix: " + err.Error()
			return b
		}
		label = "fix " + label
	}
	if _, err := a.deploy(lane.Owner, "clone", b.clone, label, files); err != nil {
		b.infra = "clone-failed: " + err.Error()
		return b
	}
	for _, role := range roles {
		key := lane.Hopper
		if role == "lure" {
			key = lane.Attacker
		}
		path := a.helperPath(b.n, role)
		saved := a.n
		a.n = b.n - 1 // the helper shares the clone's number (its path is derived from it)
		_, err := a.deploy(key, role, path, label, probe.Helper(role, path, b.clone, calls))
		a.n = saved
		if err != nil {
			b.infra = role + " deploy failed: " + err.Error()
			return b
		}
		if role == "hop" {
			b.hop = path
		} else {
			b.lure = path
		}
	}
	b.spec = a.spec(b.n)
	s0a, err1 := fingerprint.Read(a.c, b.spec)
	if a.l.Name == lane.Onyx.Name && err1 == nil {
		// onyx-1 makes a block every ~3.3 s with no tx (evidence/precheck/
		// onyx-block-time.txt, read-only /status): two back-to-back reads
		// straddle one only sometimes, so a clock would be caught as volatile on
		// one clone and not the next (a2a r04). Read again only after the
		// height moved, so every clone sets aside the same reads.
		if h, err := a.c.Height(); err != nil {
			err1 = fmt.Errorf("height before the second idle read: %w", err)
		} else if _, err := a.c.WaitAbove(h, 30*time.Second); err != nil {
			err1 = fmt.Errorf("second idle read: %w", err)
		}
	}
	s0b, err2 := fingerprint.Read(a.c, b.spec)
	if err1 != nil || err2 != nil {
		b.infra = "fingerprint: " + errString(firstErr(err1, err2))
		return b
	}
	if a.rec.S0 == nil {
		a.rec.S0 = &s0a
	}
	b.s0 = s0a
	// volatile reads (block height, time) are dropped from every diff on this
	// clone instead of greying the row: no state moves without a tx
	b.drop, b.volatile = fingerprint.Volatile(s0a, s0b)
	return b
}

func rolesFor(persona string) []string {
	switch persona {
	case classify.P3:
		return []string{"hop"}
	case classify.P4:
		return []string{"lure"}
	}
	return nil
}

// cell runs one persona tx on a fresh clone and observes it.
func (a *auditor) cell(f analyze.Func, call probe.Call, persona string, attempt int, dOwner []string) *classify.Obs {
	label := fmt.Sprintf("%s %s #%d", f.Name, persona, attempt)
	b := a.prepare(rolesFor(persona), []probe.Call{call}, label)
	return a.probe(b, f, call, persona, attempt, dOwner)
}

// probe sends one persona tx at box b and observes the state change.
func (a *auditor) probe(b *box, f analyze.Func, call probe.Call, persona string, attempt int, dOwner []string) *classify.Obs {
	o := &classify.Obs{Clone: b.clone}
	if b.infra != "" {
		o.Infra = b.infra
		return o
	}
	o.Volatile, o.Partial = b.volatile, a.partial
	if a.l.Name != "local" { // the clone and its helper must still be live right before the tx
		for _, pth := range []string{b.clone, map[string]string{classify.P3: b.hop, classify.P4: b.lure}[persona]} {
			if pth == "" {
				continue
			}
			if st, _, err := a.c.WaitLive(pth, 0); err != nil {
				o.Infra = "clone-failed: " + pth + " is " + st + " right before the tx"
				return o
			}
		}
	}
	gas := a.gasFor(f.Name, persona)
	var r gnokey.Receipt
	var err error
	via := ""
	switch persona {
	case classify.P5:
		r, err = a.c.Call(lane.Owner, b.clone, f.Name, gas, probe.CLIArgs(call.Args)...)
	case classify.P1:
		r, err = a.c.Call(lane.Stranger, b.clone, f.Name, gas, probe.CLIArgs(call.Args)...)
	case classify.P3:
		via = b.hop
		r, err = a.c.Call(lane.Stranger, via, f.Name, gas)
	case classify.P4:
		via = b.lure
		r, err = a.c.Call(lane.Owner, via, f.Name, gas)
	case classify.P2:
		via = fmt.Sprintf("gno.land/e/%s/run", lane.Runner.Address)
		a.genSeq++
		gen := filepath.Join(a.dir, "gen", fmt.Sprintf("%03d-run-%d", b.n, a.genSeq))
		os.MkdirAll(gen, 0o755)
		file := filepath.Join(gen, "run.gno")
		os.WriteFile(file, []byte(probe.RunScript(b.clone, call)), 0o644)
		r, err = a.c.Run(lane.Runner, file, gas)
	}
	a.scrub(&r)
	raw := a.saveRaw(fmt.Sprintf("%s-%s-%d", f.Name, persona, attempt), r)
	a.rec.Txs = append(a.rec.Txs, TxRec{Seq: a.seq, Func: f.Name, Persona: persona, Attempt: attempt, Clone: b.clone, Via: via, Receipt: r, Raw: raw})
	o.Sent, o.Hash, o.OK, o.Panic = r.Hash != "", r.Hash, r.OK, firstNonEmpty(r.PanicMsg, r.ErrorData)
	if err != nil && r.Hash == "" {
		o.Infra = "not broadcast: " + err.Error()
		return o
	}
	s1, err := fingerprint.Read(a.c, b.spec)
	if err != nil {
		o.Infra = "fingerprint after: " + err.Error()
		return o
	}
	o.Diff = fingerprint.Diff(b.s0, s1, b.drop)
	o.Changed = len(o.Diff) > 0
	if persona == classify.P5 && attempt == 1 {
		o.EqOwner = true
	} else {
		o.EqOwner = o.Changed && fingerprint.Equal(o.Diff, dOwner)
	}
	if persona == classify.P1 && o.Changed && !o.EqOwner {
		o.EqOwnerAsCaller = fingerprint.EqualAsCaller(o.Diff, dOwner, lane.Stranger.Address, lane.Owner.Address)
	}
	if !r.OK {
		o.Attr, o.Infra = a.attribute(r, f, b.clone, via)
	}
	return o
}

func firstErr(e ...error) error {
	for _, x := range e {
		if x != nil {
			return x
		}
	}
	return nil
}

var reFrameFull = regexp.MustCompile(`(?m)^(\S+) at (gno\.land/\S+)/([^/\s]+\.gno):(\d+)\s*$`)

// attribute decides whether a failed tx was refused by the clone (or a p/
// package it imports) and at which panic site; otherwise it names why not.
func (a *auditor) attribute(r gnokey.Receipt, f analyze.Func, clone, via string) (*classify.Attr, string) {
	if r.PanicFrame == "" && strings.Contains(r.Raw, "\nStacktrace:\n") {
		// the VM printed a stack, but gnokey.ParseReceipt could not read its top
		// frame from it: the panic text spans lines or repeats the stack header
		// (the realm's own bytes), or the top frame is a defer or native one.
		// Text in that output is the target's, so it never decides a refusal.
		return nil, classify.InfraNoTrustedFrame + " (multi-line panic text, or a defer/native frame)"
	}
	if m := reFrameFull.FindStringSubmatch(r.PanicFrame); m != nil {
		pkg, file := m[2], m[3]
		line, _ := strconv.Atoi(m[4])
		var sites []refusal.Site
		switch {
		case pkg == clone:
			sites = a.sites
		case a.psites[pkg] != nil:
			sites = a.psites[pkg]
		case pkg == via || strings.HasPrefix(pkg, "gno.land/e/"):
			return nil, "panic inside the probe's own helper (" + pkg + ")"
		default:
			return nil, "panic in an unexpected package (" + pkg + ")"
		}
		label := pkg
		if pkg == clone {
			label = a.rep.Package
		}
		if at := siteOnLine(sites, file, line, r.PanicMsg); at != nil {
			kind := at.Kind
			if kind == refusal.Identity && at.Why == refusal.WhyCallerVsParam {
				// the helper compares the caller with its own parameter: a guard
				// only if this function did not hand it the sender's own choice
				key := at.Func
				if pkg != clone {
					key = pkg + "." + at.Func
				}
				if a.fed[f.Name][key] {
					kind = refusal.Unclassified
				}
			}
			return &classify.Attr{Pkg: label, Func: at.Func, File: file, Line: line, Kind: kind, Message: r.PanicMsg, By: "frame"}, ""
		}
		// the frame is at no panic(…) call site: a runtime error (nil
		// dereference, index out of range, …), not a refusal — it never makes
		// the row owner-only (P1 grey infra-failure); the impostors still knock
		return nil, fmt.Sprintf(classify.InfraRuntimeError+"%s at %s:%d (no panic(…) site)", label, file, line)
	}
	if r.PanicMsg == "" {
		return nil, "unattributed failure: " + firstNonEmpty(r.ErrorData, "no panic text")
	}
	// panic text with no stack block to read a frame from: the text is the
	// target's own bytes, so it is shown and never matched to a site (a2a r08:
	// a text-match fallback stood here, unused by every committed run and at
	// odds with "attributed only from the VM's own stack block")
	return nil, classify.InfraNoStack + " (the text is never matched to a site)"
}

// siteOnLine picks the panic(…) site a trusted frame points at. Two panics on
// one line (if bad { panic("auth") } else { panic("need " + n) }) are told
// apart by the panic text; when the text does not pick exactly one and their
// kinds differ, the refusal is the clone's but its kind is unclassified, as in
// the text fallback (a2a r08: the first site on the line used to win).
func siteOnLine(sites []refusal.Site, file string, line int, msg string) *refusal.Site {
	var on, said []refusal.Site
	for _, s := range sites {
		if s.File == file && s.Line == line {
			on = append(on, s)
			if !s.Dynamic && (s.Message == msg || s.Prefix && strings.HasPrefix(msg, s.Message)) {
				said = append(said, s)
			}
		}
	}
	switch {
	case len(on) == 0:
		return nil
	case len(on) == 1:
		return &on[0]
	case len(said) == 1:
		return &said[0]
	}
	at := on[0]
	for _, s := range on[1:] {
		if s.Kind != at.Kind {
			at.Kind = refusal.Unclassified
		}
	}
	return &at
}

func verdict(rows []RowRec) string {
	var open, openRealm, red, latent, green, blocked, grey []string
	for _, r := range rows {
		cells := r.Result.Cells
		if cells[classify.P1].State == classify.Open {
			open = append(open, r.Result.Func)
		} else if cells[classify.P3].State == classify.OpenRealm {
			openRealm = append(openRealm, r.Result.Func)
		}
		for _, p := range classify.Personas {
			switch cells[p].State {
			case classify.Red:
				red = append(red, r.Result.Func+"/"+p)
			case classify.Latent:
				latent = append(latent, r.Result.Func+"/"+p)
			case classify.Green:
				green = append(green, r.Result.Func+"/"+p)
			case classify.Blocked:
				blocked = append(blocked, r.Result.Func+"/"+p)
			case classify.Grey:
				grey = append(grey, r.Result.Func+"/"+p)
			}
		}
	}
	var parts []string
	if len(open) > 0 {
		parts = append(parts, "open to anyone: "+strings.Join(open, ", ")+" — intended?")
	}
	if len(openRealm) > 0 {
		parts = append(parts, "open to any realm (non-crossing writer): "+strings.Join(openRealm, ", ")+" — intended?")
	}
	parts = append(parts, fmt.Sprintf("%d let in (red)", len(red)))
	if len(latent) > 0 {
		parts = append(parts, fmt.Sprintf("%d latent (MsgRun, local)", len(latent)))
	}
	parts = append(parts, fmt.Sprintf("%d turned away", len(green)), fmt.Sprintf("%d blocked", len(blocked)), fmt.Sprintf("%d grey", len(grey)))
	return strings.Join(parts, " · ")
}

// write saves run.json and matrix.tsv (expected.tsv columns; P2 lands in the
// column of this run's lane).
func (a *auditor) write() error {
	if err := writeJSON(filepath.Join(a.dir, "run.json"), a.rec); err != nil {
		return err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# lane=%s chain=%s run=%s target=%s — every hash in run.json is a %s-lane hash\n", a.l.Name, a.l.ChainID, a.run, a.target, a.l.Name)
	status := a.rec.Status
	if status == "" {
		status = "in-progress"
	}
	fmt.Fprintf(&b, "# status=%s rows=%d/%d%s\n", status, len(a.rec.Rows), a.rec.RowsPlanned, map[bool]string{true: " reason=" + a.rec.Reason, false: ""}[a.rec.Reason != ""])
	b.WriteString("sample\tfunction\tP5_owner\tP1_stranger\tP3_hop\tP4_lured\tP2_" + a.l.Name + "\n")
	for _, r := range a.rec.Rows {
		fmt.Fprintf(&b, "%s\t%s", a.rep.Package, r.Result.Func)
		for _, p := range []string{classify.P5, classify.P1, classify.P3, classify.P4, classify.P2} {
			b.WriteString("\t" + r.Result.Cells[p].Token())
		}
		b.WriteString("\n")
	}
	return os.WriteFile(filepath.Join(a.dir, "matrix.tsv"), []byte(b.String()), 0o644)
}

// FixRec is the A10 check for one red row: the fix line applied to fresh
// clones; the owner's call still has D_owner and every red persona is now an
// attributed identity refusal.
type FixRec struct {
	Func     string                   `json:"func"`
	Class    string                   `json:"red_class"`
	FixLine  string                   `json:"fix_line"`
	Applied  string                   `json:"applied"`
	Baseline *classify.Obs            `json:"owner_baseline"`
	Attacks  map[string]*classify.Obs `json:"attacks"`
	Verified bool                     `json:"verified"`
	Why      string                   `json:"why,omitempty"`
	Sites    []refusal.Site           `json:"fixed_refusal_sites,omitempty"`
}

func (a *auditor) fixCheck(f analyze.Func, call probe.Call, res classify.Result, dOwner []string) FixRec {
	fr := FixRec{Func: f.Name, Class: res.Class, FixLine: res.Fix, Attacks: map[string]*classify.Obs{}}
	guard := "" // inline the guard: p/whogoes stayed inert on onyx-1 (our inference: its approver parks p/ packages that take a realm value), so a clone importing it might never go live
	probeFiles, applied, err := probe.Fix(mustRewrite(a), f.Name, res.Class, lane.Owner.Address, guard)
	if err != nil {
		fr.Why = err.Error()
		return fr
	}
	fr.Applied = applied
	sites, err := refusal.Sites(probeFiles)
	if err != nil {
		fr.Why = err.Error()
		return fr
	}
	fr.Sites = sites
	fed, err := refusal.SenderFed(probeFiles)
	if err != nil {
		fr.Why = err.Error()
		return fr
	}
	oldSites, oldFed, hadGuard := a.sites, a.fed, a.psites[guard] != nil
	a.sites, a.fed = sites, fed
	if guard != "" && !hadGuard {
		if p, err := fetch.Fetch(a.c, guard); err == nil {
			a.psites[guard], _ = refusal.Sites(fetch.GnoFiles(p.Files))
		}
	}
	a.override = func(in map[string]string) (map[string]string, error) {
		out, _, err := probe.Fix(in, f.Name, res.Class, lane.Owner.Address, guard)
		return out, err
	}
	defer func() { a.sites, a.fed, a.override = oldSites, oldFed, nil }()
	fr.Baseline = a.cell(f, call, classify.P5, 1, dOwner)
	fr.Baseline.EqOwner = fr.Baseline.Changed && fingerprint.Equal(fr.Baseline.Diff, dOwner)
	ok := fr.Baseline.OK && fr.Baseline.EqOwner
	if !ok {
		fr.Why = "the fixed clone no longer gives the owner D_owner"
	}
	attacks := append([]string(nil), res.RedSet...)
	if res.Cells[classify.P2].State == classify.Latent {
		attacks = append(attacks, classify.P2) // the same fix must also turn the MsgRun persona away
	}
	for _, p := range attacks {
		o := a.cell(f, call, p, 1, dOwner)
		fr.Attacks[p] = o
		if o.OK || o.Attr == nil || o.Attr.Kind != refusal.Identity || o.Changed {
			ok = false
			fr.Why = strings.TrimPrefix(fr.Why+"; "+p+" not an attributed identity refusal on the fixed clone", "; ")
		}
	}
	fr.Verified = ok
	return fr
}

// mustRewrite is the first clone's rewritten files (the fix is applied to each
// fresh clone again with its own module path).
func mustRewrite(a *auditor) map[string]string { return a.rec.Rewrite.Files }

// ---- Onyx cell planner (P0b-5): driven by a finished local run of the same
// target. Cells the local lane saw refused share one clone (its fingerprint
// must still be S0 before every tx); every cell expected to succeed gets its
// own fresh clone; gas-wanted = local gas_used × 1.5; any outcome that
// disagrees with the local lane is grey repro-mismatch, never promoted.

const maxSharedExtra = 2

// sizedAddpkgGas: 50M covers every sample; a big package (the 56 KB registry
// measured 79M) gets 50M + 1500 gas per source byte, capped at 500M.
func sizedAddpkgGas(files map[string]string) int64 {
	n := 0
	for _, src := range files {
		n += len(src)
	}
	return sizedGas(n)
}

func sizedGas(n int) int64 {
	return min(max(addpkgGas, addpkgGas+int64(n)*1500), 500_000_000)
}

// addpkgGasFor: without a plan, sized to the source (sizedGas); with a plan,
// the largest local addpkg of that role × 1.5 (a shared helper forwards every
// row: × 3), never above the sized ceiling.
func (a *auditor) addpkgGasFor(role string, size int) int64 {
	if a.plan == nil {
		return sizedGas(size)
	}
	var max int64
	for _, inv := range a.plan.Inventory {
		if inv.Role == role && inv.GasUsed > max {
			max = inv.GasUsed
		}
	}
	if max == 0 {
		return sizedGas(size)
	}
	g := max * 3 / 2
	if role != "clone" {
		g = max * 3
	}
	return min(g, sizedGas(size))
}

func (a *auditor) gasFor(fn, persona string) int64 {
	if a.plan == nil {
		return callGas
	}
	var max, any int64
	for _, t := range a.plan.Txs {
		if t.GasUsed > any {
			any = t.GasUsed
		}
		// floor = the owner's successful call: a cell refused locally may
		// succeed remotely and must not run out of gas doing so
		if t.Func == fn && (t.Persona == persona || t.Persona == classify.P5 && t.OK) && t.GasUsed > max {
			max = t.GasUsed
		}
	}
	if max == 0 {
		max = any // no local tx for this cell: the run's largest call
	}
	if max == 0 {
		return callGas
	}
	g := max * 3 / 2
	if g < 1_000_000 {
		g = 1_000_000
	}
	return g
}

// localCell is the local run's classified cell for fn/persona.
func (a *auditor) localCell(fn, persona string) (classify.Cell, bool) {
	for _, r := range a.plan.Rows {
		if r.Result.Func == fn {
			c, ok := r.Result.Cells[persona]
			return c, ok
		}
	}
	return classify.Cell{}, false
}

// sharedOK: the local lane saw this cell refused, so it may run on the shared clone.
func (a *auditor) sharedOK(fn, persona string) bool {
	if a.plan == nil {
		return false
	}
	c, ok := a.localCell(fn, persona)
	return ok && (c.State == classify.Green || c.State == classify.Blocked ||
		(c.State == classify.NA && persona == classify.P1))
}

func (a *auditor) sharedProbe(f analyze.Func, call probe.Call, persona string, attempt int, dOwner []string, calls []probe.Call) *classify.Obs {
	for {
		if a.shared == nil {
			if a.sharedFails > maxSharedExtra {
				return &classify.Obs{Infra: fmt.Sprintf("clone-failed: the shared clone failed to deploy %d times", a.sharedFails)}
			}
			if a.sharedExtra > maxSharedExtra {
				return &classify.Obs{Infra: "repro-mismatch: shared clones diverged more than twice"}
			}
			a.shared = a.prepare([]string{"hop", "lure"}, calls, "shared refusal clone")
			a.rec.Shared = append(a.rec.Shared, a.shared.clone)
		}
		if a.shared.infra != "" {
			o := &classify.Obs{Clone: a.shared.clone, Infra: a.shared.infra}
			a.shared, a.sharedFails = nil, a.sharedFails+1
			return o
		}
		now, err := fingerprint.Read(a.c, a.shared.spec)
		if err != nil || len(fingerprint.Diff(a.shared.s0, now, a.shared.drop)) > 0 {
			a.rec.Divergences = append(a.rec.Divergences, fmt.Sprintf("%s: state moved before %s %s", a.shared.clone, f.Name, persona))
			a.shared, a.sharedExtra = nil, a.sharedExtra+1
			continue
		}
		o := a.probe(a.shared, f, call, persona, attempt, dOwner)
		if o.Changed || o.OK {
			// the refusal the local lane saw did not happen here: the shared
			// clone is spent; the cell is re-run alone on a fresh clone
			a.rec.Divergences = append(a.rec.Divergences, fmt.Sprintf("%s: %s %s moved the shared clone (tx %s); re-run on a fresh clone", a.shared.clone, f.Name, persona, o.Hash))
			a.shared, a.sharedExtra = nil, a.sharedExtra+1
			return a.cell(f, call, persona, attempt, dOwner)
		}
		return o
	}
}

// laneCheck turns every cell that disagrees with the local lane into grey
// repro-mismatch (P2 is compared only when both lanes let wgt-runner MsgRun).
func (a *auditor) laneCheck(res *classify.Result) {
	if a.plan == nil {
		return
	}
	remoteRun := a.rec.MsgRunOpen && classify.LatentLane(a.l.Name)
	for _, p := range classify.Personas {
		got := res.Cells[p]
		if p == classify.P2 && a.plan.MsgRunOpen && !remoteRun && got.Token() == "grey:msgrun-closed" {
			continue // expected: MsgRun is closed here, the local lane ran it
		}
		lc, ok := a.localCell(res.Func, p)
		if unjudged(got) || ok && unjudged(lc) {
			continue // a cell that could not be judged on one lane is grey for its own reason, not a disagreement
		}
		same := ok && lc.Token() == got.Token()
		switch {
		case !same:
		case got.State == classify.OK || got.State == classify.Red || got.State == classify.Latent || got.State == classify.Open || got.State == classify.OpenRealm:
			same = fingerprint.Equal(lc.Effect, got.Effect)
		case got.State == classify.Green || got.State == classify.Blocked:
			same = refuserFunc(lc.Refuser) == refuserFunc(got.Refuser)
		}
		if same {
			continue
		}
		if !ok {
			lc = classify.Cell{State: "missing"}
		}
		a.rec.LaneDisagreements = append(a.rec.LaneDisagreements,
			fmt.Sprintf("%s %s: %s lane %s, local lane %s", res.Func, p, a.l.Name, got.Token(), lc.Token()))
		res.Cells[p] = classify.Cell{Lane: a.l.Name, State: classify.Grey, Reason: "repro-mismatch", Hashes: got.Hashes, Clones: got.Clones, Panic: got.Panic}
	}
	// the row's premise (owner baseline, stranger refused) disagreed across
	// lanes: no attack cell on it may stand
	if c := res.Cells[classify.P3]; res.Kind == classify.KindBorrow && c.State != classify.OpenRealm {
		res.Fix = "" // the borrow row's fix line belongs to an open-realm cell only
	}
	if res.Cells[classify.P5].Reason == "repro-mismatch" || res.Cells[classify.P1].Reason == "repro-mismatch" {
		knock := []string{classify.P3, classify.P4, classify.P2}
		if res.Cells[classify.P5].Reason == "repro-mismatch" {
			// P1 is judged against D_owner too: a disputed baseline cannot
			// carry a green stranger (the registry refuses green without P5 ok)
			knock = append([]string{classify.P1}, knock...)
		}
		for _, p := range knock {
			c := res.Cells[p]
			if c.State == classify.Grey && c.Reason == "msgrun-closed" {
				continue
			}
			if !(c.State == classify.Grey && c.Reason == "repro-mismatch") {
				res.Cells[p] = classify.Cell{Lane: a.l.Name, State: classify.Grey, Reason: "repro-mismatch", Hashes: c.Hashes, Clones: c.Clones, Panic: c.Panic}
			}
		}
		res.OwnerOnly, res.Class, res.Fix = false, "", ""
	}
	res.RedSet = nil
	for _, p := range []string{classify.P3, classify.P4} {
		if res.Cells[p].State == classify.Red {
			res.RedSet = append(res.RedSet, p)
		}
	}
	if res.Class != "" {
		res.Class, res.Fix = classify.ClassOf(res.RedSet, res.Cells[classify.P2].State == classify.Latent)
	}
}

// Budget is the planner's per-key cost estimate for this audit.
type Budget struct {
	Lane      string `json:"lane"`
	Key       string `json:"key"`
	Ugnot     int64  `json:"estimate_ugnot"`
	Balance   int64  `json:"balance_ugnot"`
	Sufficent bool   `json:"holds_1_5x"`
}

// budget estimates what each signing key spends, from the local run's own
// measurements: storage at 100 ugnot/byte (0.1 GNOT per KB, P0a) plus the
// gas fee at local gas × 1.5, + 2 spare shared clones. It refuses when a key
// holds less than 1.5× its share.
func (a *auditor) budget() ([]Budget, error) {
	est := map[string]int64{}
	cost := func(inv Inv) int64 { return inv.Storage*100 + (a.addpkgGasFor(inv.Role, int(inv.Storage))+999)/1000 }
	// would this local inventory item be deployed by the planner? Cells the
	// local lane saw refused ride the shared clone; P2 sends nothing where
	// MsgRun is closed.
	fresh := func(forWhat string) bool {
		f := strings.Fields(strings.TrimPrefix(forWhat, "fix "))
		if len(f) < 3 {
			return true
		}
		if f[1] == classify.P2 && !(a.rec.MsgRunOpen && classify.LatentLane(a.l.Name)) {
			return false
		}
		return strings.HasPrefix(forWhat, "fix ") || f[2] != "#1" || !a.sharedOK(f[0], f[1])
	}
	done := map[string]bool{} // --resume: finished rows are already paid for
	for _, r := range a.rec.Rows {
		done[r.Result.Func] = true
	}
	maxRole := map[string]Inv{}
	for _, inv := range a.plan.Inventory {
		if inv.Storage > maxRole[inv.Role].Storage {
			maxRole[inv.Role] = inv
		}
		if f := strings.Fields(strings.TrimPrefix(inv.For, "fix ")); len(f) > 0 && done[f[0]] {
			continue
		}
		if fresh(inv.For) {
			est[inv.Signer] += cost(inv)
		}
	}
	for _, role := range []string{"clone", "hop", "lure"} { // shared clone + 1 spare (helpers forward every row: ×2)
		if inv, ok := maxRole[role]; ok {
			k := int64(2)
			if role != "clone" {
				k = 4
			}
			est[inv.Signer] += k * cost(inv)
		}
	}
	for _, t := range a.plan.Txs {
		if done[t.Func] || t.Persona == classify.P2 && !(a.rec.MsgRunOpen && classify.LatentLane(a.l.Name)) {
			continue
		}
		est[t.Key] += (a.gasFor(t.Func, t.Persona) + 999) / 1000
	}
	var out []Budget
	var short []string
	for _, k := range lane.All {
		e := est[k.Name]
		if e == 0 {
			continue
		}
		b := Budget{Lane: a.l.Name, Key: k.Name, Ugnot: e}
		bal, err := a.c.Balance(k.Address)
		if err != nil {
			short = append(short, k.Name+" balance query failed: "+err.Error())
			continue
		}
		b.Balance, _ = strconv.ParseInt(strings.TrimSuffix(bal, "ugnot"), 10, 64)
		b.Sufficent = b.Balance*2 >= e*3
		if !b.Sufficent {
			short = append(short, fmt.Sprintf("%s holds %d ugnot < 1.5 × %d", k.Name, b.Balance, e))
		}
		out = append(out, b)
	}
	if len(short) > 0 && a.l.Name != "local" {
		return out, fmt.Errorf("planner refuses to broadcast: %s (fund from wgt-deployer, or ask the faucet for another drip)", strings.Join(short, "; "))
	}
	return out, nil
}

// refuserFunc: a refuser is already lane-independent (the clone's package
// name or a p/ path, + the function), so it compares as is.
func refuserFunc(r string) string { return r }

// preflightRow stops an audit before it burns money on a broken lane: three
// consecutive clone/helper deploy failures, or (remote lanes) wgt-owner
// holding less than 1.5 × one clone.
func (a *auditor) preflightRow() string {
	if a.l.Name == "local" { // nothing is spent on the local lane: a failure is a grey cell, not an abort
		return ""
	}
	if a.failStreak >= 3 {
		return fmt.Sprintf("%d consecutive clone/helper deploy failures", a.failStreak)
	}
	if a.infraRows >= 3 {
		return fmt.Sprintf("%d consecutive rows where no tx could be judged", a.infraRows)
	}
	if a.plan == nil {
		return ""
	}
	var clone int64
	for _, inv := range a.plan.Inventory {
		if inv.Role == "clone" {
			clone = max(clone, inv.Storage*100+(a.addpkgGasFor("clone", int(inv.Storage))+999)/1000)
		}
	}
	bal, err := a.c.Balance(lane.Owner.Address)
	if err != nil {
		return "" // unknown is not zero: the deploy itself will fail and count toward the breaker
	}
	have, _ := strconv.ParseInt(strings.TrimSuffix(bal, "ugnot"), 10, 64)
	if have*2 < clone*3 {
		return fmt.Sprintf("wgt-owner holds %d ugnot < 1.5 × one clone (%d)", have, clone)
	}
	return ""
}

// resume loads the checkpoint run.json written after every finished row.
func (a *auditor) resume() error {
	b, err := os.ReadFile(filepath.Join(a.dir, "run.json"))
	if err != nil {
		return err
	}
	prev := &RunRecord{}
	if err := json.Unmarshal(b, prev); err != nil {
		return err
	}
	// the checkpoint's rows and hashes are kept, so it must be the same
	// observation: run, lane, chain, target path and source (the rewrite is
	// compared once audit has computed it). A chain reset under the same
	// lane name, or another realm with the same bytes, starts a new run (a2a r08)
	if prev.Run != a.run || prev.Lane != a.l.Name || prev.ChainID != a.rec.ChainID ||
		prev.Target != a.rec.Target || prev.TargetGnoSHA != a.rec.TargetGnoSHA {
		return fmt.Errorf("checkpoint is run %s lane %s chain %s target %s source %s; this is run %s lane %s chain %s target %s source %s",
			prev.Run, prev.Lane, prev.ChainID, prev.Target, prev.TargetGnoSHA, a.run, a.l.Name, a.rec.ChainID, a.rec.Target, a.rec.TargetGnoSHA)
	}
	a.prevRewrite = prev.Rewrite
	r := a.rec
	r.Started, r.Rows, r.Txs, r.Inventory, r.Repro, r.Fix = prev.Started, prev.Rows, prev.Txs, prev.Inventory, prev.Repro, prev.Fix
	r.Shared, r.Divergences, r.LaneDisagreements, r.S0 = prev.Shared, prev.Divergences, prev.LaneDisagreements, prev.S0
	r.Resumed = append(prev.Resumed, now())
	// a row with any observation the lane failed to judge is re-run, never
	// frozen; the target's own panic is a result, kept like any other
	keep := map[string]bool{}
	var rows []RowRec
	fixLaneFault := map[string]bool{} // a fix proof the lane failed to judge is re-run with its row (a2a r08)
	for _, x := range r.Fix {
		if classify.LaneFault(x.Baseline) {
			fixLaneFault[x.Func] = true
		}
		for _, o := range x.Attacks {
			if classify.LaneFault(o) {
				fixLaneFault[x.Func] = true
			}
		}
	}
	for _, row := range r.Rows {
		ok := !fixLaneFault[row.Result.Func]
		for _, obs := range row.Row.Obs {
			for _, o := range obs {
				if classify.LaneFault(o) {
					ok = false
				}
			}
		}
		if ok {
			rows, keep[row.Result.Func] = append(rows, row), true
		}
	}
	r.Rows = rows
	var repro []Repro
	for _, x := range r.Repro {
		if keep[x.Func] {
			repro = append(repro, x)
		}
	}
	var fix []FixRec
	for _, x := range r.Fix {
		if keep[x.Func] {
			fix = append(fix, x)
		}
	}
	r.Repro, r.Fix = repro, fix
	mentionsDropped := func(line string) bool {
		for _, row := range prev.Rows {
			if !keep[row.Result.Func] && (strings.HasPrefix(line, row.Result.Func+" ") || strings.Contains(line, " "+row.Result.Func+" ")) {
				return true
			}
		}
		return false
	}
	var dis, div []string
	for _, x := range r.LaneDisagreements {
		if !mentionsDropped(x) {
			dis = append(dis, x)
		}
	}
	for _, x := range r.Divergences {
		if !mentionsDropped(x) {
			div = append(div, x)
		}
	}
	r.LaneDisagreements, r.Divergences = dis, div
	for _, inv := range r.Inventory {
		a.n = max(a.n, inv.N)
	}
	a.n += 10 // a hard kill can leave deployed clones the checkpoint never listed
	raws, _ := os.ReadDir(filepath.Join(a.dir, "raw"))
	gens, _ := os.ReadDir(filepath.Join(a.dir, "gen"))
	a.seq, a.genSeq = len(raws), len(gens)
	return nil
}

func unjudged(c classify.Cell) bool {
	return c.State == classify.Grey && (c.Reason == "infra-failure" || c.Reason == "clone-failed")
}
