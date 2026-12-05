// Command wgt is Who Goes There's CLI. It clones a deployed realm under our
// sandbox namespace and calls every exported function as five impostors. This file wires the stages; the work lives in internal/.
//
//	wgt clone <pkgpath> --lane local|onyx   fetch → rewrite → typecheck → addpkg → live
//	wgt audit <pkgpath> --lane local        clone → five personas → classify → run.json + matrix.tsv
//	wgt expect <run-dir>                    compare a run's matrices with samples/expected.tsv
//	wgt analyze <dir|pkgpath>               rows, getters, external-realm tags, refusal kinds
//	wgt parsecheck <pkgpath>... --save DIR  read-only: fetch and parse live packages
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/edycutjong/whogoes/internal/analyze"
	"github.com/edycutjong/whogoes/internal/fetch"
	"github.com/edycutjong/whogoes/internal/gnokey"
	"github.com/edycutjong/whogoes/internal/lane"
	"github.com/edycutjong/whogoes/internal/refusal"
	"github.com/edycutjong/whogoes/internal/rewrite"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	var err error
	switch os.Args[1] {
	case "clone":
		err = cmdClone(os.Args[2:])
	case "audit":
		err = cmdAudit(os.Args[2:])
	case "expect":
		err = cmdExpect(os.Args[2:])
	case "analyze":
		err = cmdAnalyze(os.Args[2:])
	case "file":
		err = cmdFile(os.Args[2:])
	case "parsecheck":
		err = cmdParsecheck(os.Args[2:])
	default:
		usage()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "wgt:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `usage:
  wgt clone <pkgpath> [--lane local|onyx] [--run ID] [--n N] [--admin-literal g1…] [--out DIR] [--public]
  wgt audit <pkgpath> [--lane local] [--run ID] [--admin-literal g1…] [--out DIR] [--public] [--no-fix]
  wgt expect <run-dir> [--lane local|onyx] [--expected samples/expected.tsv]
  wgt analyze <dir|pkgpath> [--lane local|onyx]
  wgt parsecheck <pkgpath>... [--lane onyx] --save DIR`)
	os.Exit(2)
}

// parse lets flags follow the positional arguments.
func parse(fs *flag.FlagSet, args []string) ([]string, error) {
	var pos []string
	for len(args) > 0 {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		args = fs.Args()
		if len(args) > 0 {
			pos = append(pos, args[0])
			args = args[1:]
		}
	}
	return pos, nil
}

func writeJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}

// repoRoot finds the directory holding this module's go.mod (the public repo).
func repoRoot() string {
	dir, _ := os.Getwd()
	for d := dir; d != "/" && d != "."; d = filepath.Dir(d) {
		if b, err := os.ReadFile(filepath.Join(d, "go.mod")); err == nil && strings.Contains(string(b), "module github.com/edycutjong/whogoes") {
			return d
		}
	}
	return ""
}

// inRepo reports whether path (existing or not) lies inside a checkout of this
// module: it walks up from the path itself, resolving symlinks on the deepest
// existing ancestor, so the answer does not depend on the working directory.
func inRepo(path string) bool {
	a, err := filepath.Abs(path)
	if err != nil {
		return true // fail closed
	}
	d := a
	for {
		if _, err := os.Stat(d); err == nil {
			if r, err := filepath.EvalSymlinks(d); err == nil {
				a = filepath.Join(r, strings.TrimPrefix(a, d))
			}
			break
		}
		if filepath.Dir(d) == d {
			break
		}
		d = filepath.Dir(d)
	}
	for d := a; ; d = filepath.Dir(d) {
		if b, err := os.ReadFile(filepath.Join(d, "go.mod")); err == nil &&
			strings.Contains(string(b), "module github.com/edycutjong/whogoes") {
			return true
		}
		if filepath.Dir(d) == d {
			return false
		}
	}
}

// a14Cleared reports whether target is listed in evidence/a14-cleared.txt (the
// only third-party realms that may run under the public repo or on Onyx).
func a14Cleared(root, target string) bool {
	if root == "" { // outside a checkout: never read an allowlist relative to the working directory
		return false
	}
	b, err := os.ReadFile(filepath.Join(root, "evidence", "a14-cleared.txt"))
	if err != nil {
		return false
	}
	for _, l := range strings.Split(string(b), "\n") {
		if strings.TrimSpace(l) == target {
			return true
		}
	}
	return false
}

type CloneRecord struct {
	Schema        string            `json:"schema"`
	Lane          string            `json:"lane"`
	Run           string            `json:"run"`
	N             int               `json:"n"`
	Target        string            `json:"target"`
	TargetSHA     string            `json:"target_source_sha256"`
	Owned         bool              `json:"target_owned"`
	ClonePath     string            `json:"clone_path"`
	CloneSHA      string            `json:"clone_source_sha256"`
	Status        string            `json:"status"` // live | clone-failed | ambiguous-identity | external-init
	Reason        string            `json:"reason,omitempty"`
	Rewrite       *rewrite.Result   `json:"rewrite"`
	Analysis      *analyze.Report   `json:"analysis"`
	Refusals      []refusal.Site    `json:"refusal_sites"`
	Typecheck     *gnokey.Receipt   `json:"typecheck_local,omitempty"`
	AddPkg        *gnokey.Receipt   `json:"addpkg,omitempty"`
	LiveStatus    string            `json:"live_status,omitempty"`
	LiveAfterSec  float64           `json:"live_after_s,omitempty"`
	ReadbackMatch bool              `json:"readback_sha_match"`
	RenderSHA     string            `json:"render_sha256,omitempty"`
	At            string            `json:"at"`
	Extra         map[string]string `json:"extra,omitempty"`
}

func cmdClone(args []string) error {
	fs := flag.NewFlagSet("clone", flag.ExitOnError)
	laneName := fs.String("lane", "local", "local|onyx")
	run := fs.String("run", "", "run id ([a-z0-9]+; default: base36 unix time)")
	n := fs.Int("n", 1, "clone number within the run")
	adminLit := fs.String("admin-literal", "", "admin address literal when the source has several")
	out := fs.String("out", "", "run directory (default <repo>/evidence/runs/<lane>-<run>)")
	public := fs.Bool("public", false, "allow a non-owned target's clone on Onyx / its run under build/ (A14-cleared only)")
	gas := fs.Int64("gas-wanted", 50_000_000, "addpkg gas wanted")
	pos, err := parse(fs, args)
	if err != nil || len(pos) != 1 {
		usage()
	}
	target := pos[0]
	l, err := lane.ByName(*laneName)
	if err != nil {
		return err
	}
	if *run == "" {
		*run = strconv.FormatInt(time.Now().Unix(), 36)
	}
	for _, c := range *run {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9') {
			return fmt.Errorf("run id %q: only [a-z0-9]", *run)
		}
	}
	owned := lane.Owned(target)
	root := repoRoot()
	if *out == "" {
		if !owned {
			return fmt.Errorf("%s is not ours: pass --out <kitchen dir> (rule 5: third-party runs never land in build/)", target)
		}
		if root == "" {
			return fmt.Errorf("run from inside the repo or pass --out")
		}
		*out = filepath.Join(root, "evidence", "runs", l.Name+"-"+*run)
	}
	if *public && (owned || root == "" || !a14Cleared(root, target)) {
		return fmt.Errorf("--public is only for a third-party realm listed in evidence/a14-cleared.txt")
	}
	if !owned && !*public {
		if inRepo(*out) {
			return fmt.Errorf("refusing to write a third-party run under the public repo (%s); use a kitchen dir", *out)
		}
		if l.Name == "onyx" {
			return fmt.Errorf("refusing an Onyx clone of a third-party realm without --public (A14)")
		}
	}
	c := gnokey.New(l)
	pkg, err := fetch.Fetch(c, target)
	if err != nil {
		return err
	}
	rep, err := analyze.Analyze(pkg.Files)
	if err != nil {
		return err
	}
	sites, err := refusal.Sites(pkg.Files)
	if err != nil {
		return err
	}
	base := fmt.Sprintf("gno.land/r/%s/w%sx%d", lane.Owner.Address, *run, *n)
	rw, err := rewrite.Clone(pkg.Files, base, lane.Owner.Address, *adminLit)
	if err != nil {
		return err
	}
	rec := &CloneRecord{Schema: "wgt.clone/1", Lane: l.Name, Run: *run, N: *n, Target: target, TargetSHA: pkg.SHA,
		Owned: owned, ClonePath: base + "/" + rw.Package, Rewrite: rw, Analysis: rep, Refusals: sites,
		At: time.Now().UTC().Format(time.RFC3339)}
	dir := filepath.Join(*out, "clones", fmt.Sprintf("%s-x%d", rw.Package, *n))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	finish := func() error {
		if err := writeJSON(filepath.Join(dir, "clone.json"), rec); err != nil {
			return err
		}
		fmt.Printf("%s\t%s\t%s\t%s\n", rec.Status, rec.ClonePath, hashOf(rec.AddPkg), dir)
		if rec.Status != "live" {
			return fmt.Errorf("%s: %s %s", target, rec.Status, rec.Reason)
		}
		return nil
	}
	if err := fetch.WriteDir(filepath.Join(dir, "original"), pkg.Files); err != nil {
		return err
	}
	switch {
	case rw.Ambiguous:
		rec.Status, rec.Reason = "ambiguous-identity", fmt.Sprintf("%d address literals, no admin literal identified (pass --admin-literal)", len(rw.Literals))
		return finish()
	case len(rep.InitExt) > 0:
		rec.Status, rec.Reason = "external-init", "init() or a package initialiser reaches "+strings.Join(rep.InitExt, ", ")
		return finish()
	}
	src := filepath.Join(dir, "src")
	if err := fetch.WriteDir(src, rw.Files); err != nil {
		return err
	}
	rec.CloneSHA = fetch.SourceSHA(rw.Files)
	if err := os.WriteFile(filepath.Join(dir, "clone.diff"),
		[]byte(rewrite.Diff(rw, target, rec.ClonePath)), 0o644); err != nil {
		return err
	}
	raw := filepath.Join(dir, "raw")
	os.MkdirAll(raw, 0o755)
	if l.Name != "local" { // typecheck on gnodev first: a bad package on Onyx is parked forever
		lc := gnokey.New(lane.Local)
		tr, err := lc.AddPkg(lane.Owner, src, rec.ClonePath, *gas)
		rec.Typecheck = &tr
		os.WriteFile(filepath.Join(raw, "typecheck-local.txt"), []byte(tr.Raw), 0o644)
		if err != nil || !tr.OK {
			rec.Status, rec.Reason = "clone-failed", "local typecheck failed: "+firstNonEmpty(tr.ErrorData, errString(err))
			return finish()
		}
	}
	r, err := c.AddPkg(lane.Owner, src, rec.ClonePath, *gas)
	rec.AddPkg = &r
	os.WriteFile(filepath.Join(raw, "addpkg.txt"), []byte(r.Raw), 0o644)
	if err != nil || !r.OK {
		rec.Status, rec.Reason = "clone-failed", "addpkg: "+firstNonEmpty(r.ErrorData, errString(err))
		return finish()
	}
	timeout := 20 * time.Second
	if l.Name == "onyx" {
		timeout = 5 * time.Minute
	}
	st, waited, err := c.WaitLive(rec.ClonePath, timeout)
	rec.LiveStatus, rec.LiveAfterSec = st, waited
	if err != nil {
		rec.Status, rec.Reason = "clone-failed", err.Error()
		return finish()
	}
	back, err := fetch.Fetch(c, rec.ClonePath)
	if err != nil {
		rec.Status, rec.Reason = "clone-failed", "read back: "+err.Error()
		return finish()
	}
	rec.ReadbackMatch = sameSource(back.Files, rw.Files)
	writeJSON(filepath.Join(dir, "qfuncs.json"), back.Funcs)
	if rep.HasRender {
		if render, err := c.Query("vm/qrender", rec.ClonePath+":"); err == nil {
			os.WriteFile(filepath.Join(dir, "render.txt"), []byte(render+"\n"), 0o644)
			rec.RenderSHA = fetch.SourceSHA(map[string]string{"render": render})
		}
	}
	rec.Status = "live"
	if !rec.ReadbackMatch {
		rec.Status, rec.Reason = "clone-failed", "source read back from the chain differs from what was sent"
	}
	return finish()
}

// sameSource: every .gno file is byte-identical and gnomod.toml keeps our
// module line (the chain appends its own [addpkg] table to gnomod.toml).
func sameSource(chain, sent map[string]string) bool {
	if len(chain) != len(sent) {
		return false
	}
	for n, b := range sent {
		c, ok := chain[n]
		if !ok {
			return false
		}
		if n == "gnomod.toml" {
			if !strings.HasPrefix(c, strings.TrimRight(b, "\n")) {
				return false
			}
			continue
		}
		if c != b {
			return false
		}
	}
	return true
}

func hashOf(r *gnokey.Receipt) string {
	if r == nil || r.Hash == "" {
		return "-"
	}
	return r.Hash
}

func firstNonEmpty(s ...string) string {
	for _, x := range s {
		if x != "" {
			return x
		}
	}
	return ""
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func cmdAnalyze(args []string) error {
	fs := flag.NewFlagSet("analyze", flag.ExitOnError)
	laneName := fs.String("lane", "local", "local|onyx (for a pkgpath)")
	pos, err := parse(fs, args)
	if err != nil || len(pos) != 1 {
		usage()
	}
	var files map[string]string
	if st, err := os.Stat(pos[0]); err == nil && st.IsDir() {
		files, err = fetch.ReadDir(pos[0])
		if err != nil {
			return err
		}
	} else {
		l, err := lane.ByName(*laneName)
		if err != nil {
			return err
		}
		p, err := fetch.Fetch(gnokey.New(l), pos[0])
		if err != nil {
			return err
		}
		files = p.Files
	}
	rep, err := analyze.Analyze(files)
	if err != nil {
		return err
	}
	sites, err := refusal.Sites(files)
	if err != nil {
		return err
	}
	b, _ := json.MarshalIndent(map[string]any{"analysis": rep, "refusal_sites": sites, "source_sha256": fetch.SourceSHA(files)}, "", "  ")
	fmt.Println(string(b))
	return nil
}

// cmdParsecheck fetches packages read-only and parses every .gno file with
// go/parser. Sources go to --save, which must
// be outside the public repo (third-party code is never committed).
func cmdParsecheck(args []string) error {
	fs := flag.NewFlagSet("parsecheck", flag.ExitOnError)
	laneName := fs.String("lane", "onyx", "local|onyx")
	save := fs.String("save", "", "directory for the fetched sources (outside the repo)")
	pos, err := parse(fs, args)
	if err != nil || len(pos) == 0 || *save == "" {
		usage()
	}
	if inRepo(*save) {
		return fmt.Errorf("--save must be outside the public repo")
	}
	l, err := lane.ByName(*laneName)
	if err != nil {
		return err
	}
	c := gnokey.New(l)
	pkgs, files, failed := 0, 0, 0
	for _, p := range pos {
		pkg, err := fetch.Fetch(c, p)
		if err != nil {
			fmt.Printf("FETCH-FAIL\t%s\t%v\n", p, err)
			failed++
			continue
		}
		fetch.WriteDir(filepath.Join(*save, strings.ReplaceAll(p, "/", "_")), pkg.Files)
		pkgs++
		for _, n := range pkg.Names {
			if !strings.HasSuffix(n, ".gno") {
				continue
			}
			files++
			if _, _, err := analyze.Parse(map[string]string{"f.gno": pkg.Files[n]}); err != nil {
				fmt.Printf("PARSE-FAIL\t%s/%s\t%v\n", p, n, err)
				failed++
			}
		}
	}
	fmt.Printf("packages=%d gno_files=%d failures=%d\n", pkgs, files, failed)
	if failed > 0 {
		return fmt.Errorf("%d failures", failed)
	}
	return nil
}
