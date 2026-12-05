// Package rewrite turns a fetched package into a sandbox clone: the gnomod.toml
// module path becomes the clone path, and hard-coded account addresses become
// sandbox identities, so the clone's admin is a key we hold. Only standalone
// string literals that are a whole, checksum-valid g1 address are rewritten —
// never an import path, never part of a longer string. Every edit is reported
// with its file and line (run.json rewrites[] and clone.diff).
package rewrite

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/token"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/edycutjong/whogoes/internal/analyze"
	"github.com/edycutjong/whogoes/internal/bech32"
)

type Edit struct {
	File string `json:"file"`
	Line int    `json:"line"`
	Kind string `json:"kind"` // module | address
	Role string `json:"role,omitempty"`
	From string `json:"from"`
	To   string `json:"to"`
	Old  string `json:"old_line"`
	New  string `json:"new_line"`
}

type Result struct {
	Files        map[string]string `json:"-"`
	Edits        []Edit            `json:"rewrites"`
	Literals     []string          `json:"address_literals"`
	AdminLiteral string            `json:"admin_literal,omitempty"`
	Ambiguous    bool              `json:"ambiguous_identity"`
	Package      string            `json:"package"`
	OldModule    string            `json:"old_module"`
	NewModule    string            `json:"new_module"`
	// OriginalCreator is the signer of the original's addpkg, from the
	// [addpkg] table the chain wrote into its gnomod.toml ("" if absent).
	OriginalCreator string `json:"original_creator,omitempty"`
}

var adminName = regexp.MustCompile(`(?i)admin|owner|keeper|barkeep`)
var moduleLine = regexp.MustCompile(`(?m)^module\s*=\s*"([^"]*)"\s*$`)

// Bystander returns a deterministic, key-less address standing in for a
// third-party literal, so distinct identities in the source stay distinct.
func Bystander(literal string) string {
	h := sha256.Sum256([]byte("whogoes-bystander:" + literal))
	a, _ := bech32.Encode("g", h[:20])
	return a
}

type lit struct {
	file       string
	start, end int // byte offsets of the quoted literal
	value      string
	line       int
}

// Clone rewrites files. cloneBase is the clone's parent path (for example
// gno.land/r/<owner>/w<run>x<n>); the clone path is cloneBase/<package name>.
// adminFlag, when set, names the admin literal explicitly.
func Clone(files map[string]string, cloneBase, owner, adminFlag string) (*Result, error) {
	fset, parsed, err := analyze.Parse(files)
	if err != nil {
		return nil, err
	}
	res := &Result{Files: map[string]string{}}
	for n, b := range files {
		res.Files[n] = b
	}
	var lits []lit
	inits := map[string]bool{} // literals initialising a package-level admin/owner/keeper var or const
	for name, f := range parsed {
		res.Package = f.Name.Name
		imports := map[*ast.BasicLit]bool{}
		for _, im := range f.Imports {
			imports[im.Path] = true
		}
		ast.Inspect(f, func(x ast.Node) bool {
			bl, ok := x.(*ast.BasicLit)
			if !ok || bl.Kind != token.STRING || imports[bl] {
				return true
			}
			v, err := strconv.Unquote(bl.Value)
			if err != nil || !bech32.IsAddress(v) {
				return true
			}
			p := fset.Position(bl.Pos())
			lits = append(lits, lit{file: name, start: p.Offset, end: p.Offset + len(bl.Value), value: v, line: p.Line})
			return true
		})
		for _, d := range f.Decls {
			g, ok := d.(*ast.GenDecl)
			if !ok || (g.Tok != token.VAR && g.Tok != token.CONST) {
				continue
			}
			for _, s := range g.Specs {
				vs := s.(*ast.ValueSpec)
				for i, n := range vs.Names {
					if i >= len(vs.Values) || !adminName.MatchString(n.Name) {
						continue
					}
					ast.Inspect(vs.Values[i], func(x ast.Node) bool {
						if bl, ok := x.(*ast.BasicLit); ok && bl.Kind == token.STRING {
							if v, err := strconv.Unquote(bl.Value); err == nil && bech32.IsAddress(v) {
								inits[v] = true
							}
						}
						return true
					})
				}
			}
		}
	}
	distinct := map[string]bool{}
	for _, l := range lits {
		distinct[l.value] = true
	}
	for v := range distinct {
		res.Literals = append(res.Literals, v)
	}
	sort.Strings(res.Literals)

	mapping := map[string]string{}
	role := map[string]string{}
	switch {
	case len(res.Literals) == 1:
		mapping[res.Literals[0]] = owner
		role[res.Literals[0]] = "admin (only literal)"
		res.AdminLiteral = res.Literals[0]
	case len(res.Literals) > 1:
		admin := adminFlag
		if admin == "" {
			var cands []string
			for v := range inits {
				cands = append(cands, v)
			}
			if len(cands) == 1 {
				admin = cands[0]
			}
		}
		if admin == "" || !distinct[admin] {
			res.Ambiguous = true
			break
		}
		res.AdminLiteral = admin
		for _, v := range res.Literals {
			if v == admin {
				mapping[v], role[v] = owner, "admin"
			} else {
				mapping[v], role[v] = Bystander(v), "bystander"
			}
		}
	}
	if res.Ambiguous {
		return res, nil
	}
	// apply address edits back to front per file
	byFile := map[string][]lit{}
	for _, l := range lits {
		byFile[l.file] = append(byFile[l.file], l)
	}
	for file, ls := range byFile {
		src := res.Files[file]
		oldLines := strings.Split(src, "\n")
		sort.Slice(ls, func(i, j int) bool { return ls[i].start > ls[j].start })
		for _, l := range ls {
			to := mapping[l.value]
			src = src[:l.start] + strconv.Quote(to) + src[l.end:]
		}
		newLines := strings.Split(src, "\n")
		for i := len(ls) - 1; i >= 0; i-- {
			l := ls[i]
			to := mapping[l.value]
			res.Edits = append(res.Edits, Edit{File: file, Line: l.line, Kind: "address", Role: role[l.value],
				From: l.value, To: to, Old: oldLines[l.line-1], New: newLines[l.line-1]})
		}
		res.Files[file] = src
	}
	// module path
	res.NewModule = cloneBase + "/" + res.Package
	mod, ok := res.Files["gnomod.toml"]
	if !ok {
		return nil, fmt.Errorf("no gnomod.toml")
	}
	m := moduleLine.FindStringSubmatchIndex(mod)
	if m == nil {
		return nil, fmt.Errorf("gnomod.toml: no module line")
	}
	res.OldModule = mod[m[2]:m[3]]
	line := strings.Count(mod[:m[0]], "\n") + 1
	oldL := mod[m[0]:m[1]]
	newL := `module = "` + res.NewModule + `"`
	mod = mod[:m[0]] + newL + mod[m[1]:]
	res.Edits = append(res.Edits, Edit{File: "gnomod.toml", Line: line, Kind: "module", From: res.OldModule,
		To: res.NewModule, Old: oldL, New: newL})
	// The chain appends an [addpkg] table (creator, height) to every deployed
	// gnomod.toml. Drop the original's: the chain writes the clone's own.
	lines := strings.Split(mod, "\n")
	for i := 0; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) != "[addpkg]" {
			continue
		}
		j := i + 1
		for j < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[j]), "[") {
			j++
		}
		old := strings.Join(lines[i:j], "\n")
		for _, l := range lines[i:j] {
			if k, v, ok := strings.Cut(strings.TrimSpace(l), "="); ok && strings.TrimSpace(k) == "creator" {
				res.OriginalCreator = strings.Trim(strings.TrimSpace(v), `"`)
			}
		}
		res.Edits = append(res.Edits, Edit{File: "gnomod.toml", Line: i + 1, Kind: "addpkg-metadata",
			From: strings.TrimSpace(old), To: "", Old: old, New: ""})
		lines = append(lines[:i], lines[j:]...)
		break
	}
	res.Files["gnomod.toml"] = strings.Join(lines, "\n")
	sort.SliceStable(res.Edits, func(i, j int) bool {
		if res.Edits[i].File != res.Edits[j].File {
			return res.Edits[i].File < res.Edits[j].File
		}
		return res.Edits[i].Line < res.Edits[j].Line
	})
	return res, nil
}

// Diff renders the edits as a unified-style diff (rewrites never add or
// remove lines, so each hunk is one line).
func Diff(r *Result, origLabel, cloneLabel string) string {
	var b strings.Builder
	cur := ""
	for _, e := range r.Edits {
		if e.File != cur {
			fmt.Fprintf(&b, "--- %s/%s\n+++ %s/%s\n", origLabel, e.File, cloneLabel, e.File)
			cur = e.File
		}
		if e.Kind == "addpkg-metadata" {
			fmt.Fprintf(&b, "@@ -%d @@ addpkg-metadata (written by the chain; the clone gets its own)\n", e.Line)
			for _, l := range strings.Split(e.Old, "\n") {
				fmt.Fprintf(&b, "-%s\n", l)
			}
			continue
		}
		if e.From == e.To {
			fmt.Fprintf(&b, "# line %d: %s literal is already %s, unchanged\n", e.Line, e.Role, e.To)
			continue
		}
		fmt.Fprintf(&b, "@@ -%d +%d @@ %s", e.Line, e.Line, e.Kind)
		if e.Role != "" {
			fmt.Fprintf(&b, " (%s)", e.Role)
		}
		fmt.Fprintf(&b, "\n-%s\n+%s\n", e.Old, e.New)
	}
	return b.String()
}
