package main

// wgt audit: clone → probe as five personas → classify, one fresh clone per
// cell (local lane), every red/latent re-run on a second fresh clone, every
// owner baseline run twice. Writes run.json + matrix.tsv + one raw receipt per tx.

import (
	"errors"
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
	Schema        string                    `json:"schema"`
	Lane          string                    `json:"lane"`
	ChainID       string                    `json:"chain_id"`
	Run           string                    `json:"run"`
	Target        string                    `json:"target"`
	TargetSHA     string                    `json:"target_source_sha256"`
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
	c        *gnokey.Client
	l        lane.Lane
	run, dir string
	target   string
	pkg      *fetch.Package
	rep      *analyze.Report
	sites    []refusal.Site
	psites   map[string][]refusal.Site
	adminLit string
	n, seq   int
	rec      *RunRecord
	getters  []analyze.Func
	byst     []string
	partial  bool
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
	pos, err := parse(fs, args)
	if err != nil || len(pos) != 1 {
		usage()
	}
	l, err := lane.ByName(*laneName)
	if err != nil {
		return err
	}
	if l.Name == "onyx" {
		return errors.New("onyx lane: the cell planner (shared refusal clone, fresh clones for successes) runs from a finished local run — not wired yet; run --lane local first")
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
	a.pkg, err = fetch.Fetch(a.c, a.target)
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
	a.dir = *out
	if err := os.MkdirAll(filepath.Join(a.dir, "raw"), 0o755); err != nil {
		return err
	}
	if a.sites, err = refusal.Sites(a.pkg.Files); err != nil {
		return err
	}
	a.rec = &RunRecord{Schema: "wgt.run/1", Lane: l.Name, ChainID: l.ChainID, Run: *run, Target: a.target,
		TargetSHA: a.pkg.SHA, Package: a.rep.Package, Started: now(), Analysis: a.rep, Sites: a.sites,
		PkgSites: map[string][]refusal.Site{}}
	a.psites = a.rec.PkgSites
	for _, im := range a.rep.Imports {
		if strings.HasPrefix(im.Path, "gno.land/p/") {
			p, err := fetch.Fetch(a.c, im.Path)
			if err != nil {
				return fmt.Errorf("imported %s: %w", im.Path, err)
			}
			if a.psites[im.Path], err = refusal.Sites(fetch.GnoFiles(p.Files)); err != nil {
				return err
			}
		}
	}
	a.rec.RunSubmitters, a.rec.MsgRunOpen = a.msgRunOpen()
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
	m := map[string]string{a.clonePath(n): "$CLONE", bech32.RealmAddress(a.clonePath(n)): "$CLONE_ADDR"}
	for _, role := range []string{"hop", "lure"} {
		p := a.helperPath(n, role)
		tok := "$" + strings.ToUpper(role)
		m[p], m[bech32.RealmAddress(p)] = tok, tok+"_ADDR"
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
	for _, g := range a.rep.Getters {
		if len(g.External) == 0 {
			a.getters = append(a.getters, g)
		}
	}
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

	for _, p := range plan {
		row := classify.Row{Func: p.f.Name, Kind: p.kind, Reason: p.reason, Obs: map[string][]*classify.Obs{},
			MsgRunOpen: rec.MsgRunOpen, Lane: a.l.Name}
		call := probe.Call{Func: p.f.Name, Crossing: p.crossing, Args: p.args}
		var dOwner []string
		cell := func(persona string, attempt int) *classify.Obs {
			o := a.cell(p.f, call, persona, attempt, dOwner)
			row.Obs[persona] = append(row.Obs[persona], o)
			return o
		}
		switch p.kind {
		case classify.KindCrossing:
			b := cell(classify.P5, 1)
			if b.OK && b.Changed && !b.Unstable && !b.Partial && b.Infra == "" {
				dOwner = b.Diff
				cell(classify.P5, 2)
				s := cell(classify.P1, 1)
				if s.Sent && !s.OK {
					personas := []string{classify.P3, classify.P4}
					if rec.MsgRunOpen {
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
			if rec.MsgRunOpen {
				cell(classify.P2, 1) // evidence only (the cell is skip)
			}
		}
		res := classify.Classify(row)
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
	a.n2()
	inv := Inv{N: a.n, Path: path, Role: role, For: forWhat, Signer: key.Name}
	gen := filepath.Join("gen", fmt.Sprintf("%03d-%s", a.n, role))
	dir := filepath.Join(a.dir, gen)
	if err := fetch.WriteDir(dir, files); err != nil {
		return inv, err
	}
	if role != "clone" || a.n <= 1 {
		inv.Gen = gen
	}
	inv.CloneSHA = fetch.SourceSHA(files)
	r, err := a.c.AddPkg(key, dir, path, addpkgGas)
	a.scrub(&r)
	a.saveRaw(fmt.Sprintf("addpkg-%s", role), r)
	inv.Hash, inv.Height, inv.GasUsed, inv.Storage = r.Hash, r.Height, r.GasUsed, r.StorageDelta
	if role == "clone" && a.n > 1 {
		os.RemoveAll(dir) // identical to the first clone except the module line (sha kept)
	}
	if err != nil || !r.OK {
		a.rec.Inventory = append(a.rec.Inventory, inv)
		return inv, fmt.Errorf("addpkg %s: %s", path, firstNonEmpty(r.ErrorData, errString(err)))
	}
	_, waited, err := a.c.WaitLive(path, 20*time.Second)
	inv.LiveS = waited
	a.rec.Inventory = append(a.rec.Inventory, inv)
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
	os.WriteFile(filepath.Join(a.dir, name), []byte(r.Raw), 0o644)
	return name
}

// cell runs one persona tx on a fresh clone and observes it.
func (a *auditor) cell(f analyze.Func, call probe.Call, persona string, attempt int, dOwner []string) *classify.Obs {
	o := &classify.Obs{}
	label := fmt.Sprintf("%s %s #%d", f.Name, persona, attempt)
	rw, err := rewrite.Clone(a.pkg.Files, a.cloneBase(a.n+1), lane.Owner.Address, a.adminLit)
	if err != nil {
		o.Infra = "rewrite: " + err.Error()
		return o
	}
	n := a.n + 1
	cp := a.clonePath(n)
	o.Clone = cp
	files := rw.Files
	if a.override != nil {
		if files, err = a.override(files); err != nil {
			o.Infra = "fix: " + err.Error()
			return o
		}
		label = "fix " + label
	}
	if _, err := a.deploy(lane.Owner, "clone", cp, label, files); err != nil {
		o.Infra = "clone-failed: " + err.Error()
		return o
	}
	via := ""
	switch persona {
	case classify.P3, classify.P4:
		role, key := "hop", lane.Hopper
		if persona == classify.P4 {
			role, key = "lure", lane.Attacker
		}
		via = a.helperPath(n, role)
		files := probe.Helper(role, via, cp, []probe.Call{call})
		a.n-- // the helper shares the clone's number (its path is derived from it)
		_, err := a.deploy(key, role, via, label, files)
		a.n++
		if err != nil {
			o.Infra = role + " deploy failed: " + err.Error()
			return o
		}
	}
	sp := a.spec(n)
	sp.Getters = a.getters
	s0a, err1 := fingerprint.Read(a.c, sp)
	s0b, err2 := fingerprint.Read(a.c, sp)
	if err1 != nil || err2 != nil {
		o.Infra = "fingerprint: " + errString(firstErr(err1, err2))
		return o
	}
	if a.rec.S0 == nil {
		a.rec.S0 = &s0a
	}
	drop, unstable := fingerprint.Volatile(s0a, s0b)
	o.Unstable, o.Partial = len(unstable) > 0, a.partial
	var r gnokey.Receipt
	switch persona {
	case classify.P5:
		r, err = a.c.Call(lane.Owner, cp, f.Name, callGas, probe.CLIArgs(call.Args)...)
	case classify.P1:
		r, err = a.c.Call(lane.Stranger, cp, f.Name, callGas, probe.CLIArgs(call.Args)...)
	case classify.P3:
		r, err = a.c.Call(lane.Stranger, via, f.Name, callGas)
	case classify.P4:
		r, err = a.c.Call(lane.Owner, via, f.Name, callGas)
	case classify.P2:
		via = fmt.Sprintf("gno.land/e/%s/run", lane.Runner.Address)
		gen := filepath.Join(a.dir, "gen", fmt.Sprintf("%03d-run", n))
		os.MkdirAll(gen, 0o755)
		file := filepath.Join(gen, "run.gno")
		os.WriteFile(file, []byte(probe.RunScript(cp, call)), 0o644)
		r, err = a.c.Run(lane.Runner, file, callGas)
	}
	a.scrub(&r)
	raw := a.saveRaw(fmt.Sprintf("%s-%s-%d", f.Name, persona, attempt), r)
	a.rec.Txs = append(a.rec.Txs, TxRec{Seq: a.seq, Func: f.Name, Persona: persona, Attempt: attempt, Clone: cp, Via: via, Receipt: r, Raw: raw})
	o.Sent, o.Hash, o.OK, o.Panic = r.Hash != "", r.Hash, r.OK, firstNonEmpty(r.PanicMsg, r.ErrorData)
	if err != nil && r.Hash == "" {
		o.Infra = "not broadcast: " + err.Error()
		return o
	}
	s1, err := fingerprint.Read(a.c, sp)
	if err != nil {
		o.Infra = "fingerprint after: " + err.Error()
		return o
	}
	o.Diff = fingerprint.Diff(s0a, s1, drop)
	o.Changed = len(o.Diff) > 0
	if persona == classify.P5 && attempt == 1 {
		o.EqOwner = true
	} else {
		o.EqOwner = o.Changed && fingerprint.Equal(o.Diff, dOwner)
	}
	if !r.OK {
		o.Attr, o.Infra = a.attribute(r, f, cp, via)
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
	if m := reFrameFull.FindStringSubmatch(r.Raw); m != nil {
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
		for _, s := range sites {
			if s.File == file && s.Line == line {
				return &classify.Attr{Pkg: label, Func: s.Func, File: file, Line: line, Kind: s.Kind, Message: r.PanicMsg, By: "frame"}, ""
			}
		}
		// the frame is in the clone but at no panic(…) call site (a runtime
		// panic): attributed, kind unknown → never green
		return &classify.Attr{Pkg: label, Func: m[1], File: file, Line: line, Kind: refusal.Unclassified, Message: r.PanicMsg, By: "frame"}, ""
	}
	msg := r.PanicMsg
	if msg == "" {
		return nil, "unattributed failure: " + firstNonEmpty(r.ErrorData, "no panic text")
	}
	// text fallback: sites in this function, the package functions it reaches,
	// and the p/ functions it calls.
	allowed := map[string]bool{f.Name: true}
	for _, x := range f.Reach {
		allowed[x] = true
	}
	var hit []classify.Attr
	match := func(pkg string, s refusal.Site) {
		if s.Dynamic {
			return
		}
		if s.Message == msg || (s.Prefix && strings.HasPrefix(msg, s.Message)) {
			hit = append(hit, classify.Attr{Pkg: pkg, Func: s.Func, File: s.File, Line: s.Line, Kind: s.Kind, Message: msg, By: "text"})
		}
	}
	for _, s := range a.sites {
		if allowed[s.Func] {
			match(a.rep.Package, s)
		}
	}
	for _, pc := range f.PkgCalls {
		i := strings.LastIndex(pc, ".")
		for _, s := range a.psites[pc[:i]] {
			if s.Func == pc[i+1:] {
				match(pc[:i], s)
			}
		}
	}
	if len(hit) == 0 {
		return nil, "unattributed failure: panic text matches no call site"
	}
	at := hit[0]
	for _, h := range hit[1:] {
		if h.Kind != at.Kind {
			at.Kind = refusal.Unclassified
		}
	}
	return &at, ""
}

func verdict(rows []RowRec) string {
	var open, red, latent, green, blocked, grey []string
	for _, r := range rows {
		cells := r.Result.Cells
		if cells[classify.P1].State == classify.Open || cells[classify.P3].State == classify.OpenRealm {
			open = append(open, r.Result.Func)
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
	guard := "gno.land/p/" + lane.Deployer.Address + "/whogoes"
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
	oldSites, hadGuard := a.sites, a.psites[guard] != nil
	a.sites = sites
	if !hadGuard {
		if p, err := fetch.Fetch(a.c, guard); err == nil {
			a.psites[guard], _ = refusal.Sites(fetch.GnoFiles(p.Files))
		}
	}
	a.override = func(in map[string]string) (map[string]string, error) {
		out, _, err := probe.Fix(in, f.Name, res.Class, lane.Owner.Address, guard)
		return out, err
	}
	defer func() { a.sites, a.override = oldSites, nil }()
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
