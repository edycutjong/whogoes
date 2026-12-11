package probe

import (
	"fmt"
	"go/ast"
	"go/token"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/edycutjong/whogoes/internal/analyze"
)

// adminName is how a variable that holds the admin reads (as in rewrite).
var adminName = regexp.MustCompile(`(?i)admin|owner|keeper|barkeep`)

// Fix applies a red row's fix line to a clone's (already rewritten) sources:
//
//   - origin-trust: inside the function, unsafe.OriginCaller() becomes
//     <cur>.Previous().Address(); the unsafe import is dropped when unused.
//   - realm-trust: whogoes.MustBeCaller(<admin var>, <cur>) becomes the first
//     statement, importing guardPath when absent. The admin var is the package
//     variable initialised from the owner's address (the rewritten admin literal).
//
// It returns the new files and a one-line description of the edit.
func Fix(files map[string]string, fn, class, owner, guardPath string) (map[string]string, string, error) {
	fset, parsed, err := analyze.Parse(files)
	if err != nil {
		return nil, "", err
	}
	out := map[string]string{}
	for k, v := range files {
		out[k] = v
	}
	var file string
	var decl *ast.FuncDecl
	for name, f := range parsed {
		for _, d := range f.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok && fd.Recv == nil && fd.Name.Name == fn {
				file, decl = name, fd
			}
		}
	}
	if decl == nil || len(decl.Type.Params.List) == 0 || len(decl.Type.Params.List[0].Names) == 0 {
		return nil, "", fmt.Errorf("fix: crossing function %s not found", fn)
	}
	cur := decl.Type.Params.List[0].Names[0].Name
	src := files[file]
	off := func(p token.Pos) int { return fset.Position(p).Offset }
	switch {
	case class == "origin-trust":
		alias := ""
		for _, im := range parsed[file].Imports {
			if p, _ := strconv.Unquote(im.Path.Value); p == "chain/runtime/unsafe" {
				alias = "unsafe"
				if im.Name != nil {
					alias = im.Name.Name
				}
			}
		}
		var spans [][2]int
		ast.Inspect(decl.Body, func(n ast.Node) bool {
			if c, ok := n.(*ast.CallExpr); ok && len(c.Args) == 0 {
				if s, ok := c.Fun.(*ast.SelectorExpr); ok && s.Sel.Name == "OriginCaller" {
					if id, ok := s.X.(*ast.Ident); ok && alias != "" && id.Name == alias {
						spans = append(spans, [2]int{off(c.Pos()), off(c.End())})
					}
				}
			}
			return true
		})
		if len(spans) == 0 {
			return nil, "", fmt.Errorf("fix: no unsafe.OriginCaller() in %s", fn)
		}
		sort.Slice(spans, func(i, j int) bool { return spans[i][0] > spans[j][0] })
		for _, sp := range spans {
			src = src[:sp[0]] + cur + ".Previous().Address()" + src[sp[1]:]
		}
		if !usesIdent(src, alias) {
			src = dropImport(src, alias, "chain/runtime/unsafe")
		}
		out[file] = src
		return out, fmt.Sprintf("%s: unsafe.OriginCaller() → %s.Previous().Address() (%d site(s))", fn, cur, len(spans)), nil
	case strings.HasPrefix(class, "realm-trust"):
		// Every package-level var/const initialised from the owner's address,
		// in sorted file order (never map order); the guard binds the one whose
		// name reads as the admin (admin|owner|keeper|barkeep) when exactly one
		// does, otherwise refuse: a guard bound to the wrong variable would still
		// be "verified" on a fresh clone, where every candidate holds the owner.
		var cands, named []string
		names := make([]string, 0, len(parsed))
		for n := range parsed {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, name := range names {
			for _, d := range parsed[name].Decls {
				g, ok := d.(*ast.GenDecl)
				if !ok || (g.Tok != token.VAR && g.Tok != token.CONST) {
					continue
				}
				for _, sp := range g.Specs {
					vs := sp.(*ast.ValueSpec)
					for i, v := range vs.Values {
						found := false
						ast.Inspect(v, func(n ast.Node) bool {
							if bl, ok := n.(*ast.BasicLit); ok && bl.Kind == token.STRING {
								if s, _ := strconv.Unquote(bl.Value); s == owner {
									found = true
								}
							}
							return true
						})
						if found && i < len(vs.Names) {
							cands = append(cands, vs.Names[i].Name)
							if adminName.MatchString(vs.Names[i].Name) {
								named = append(named, vs.Names[i].Name)
							}
						}
					}
				}
			}
		}
		admin := ""
		switch {
		case len(named) == 1:
			admin = named[0]
		case len(cands) == 0:
			return nil, "", fmt.Errorf("fix: no package variable holds the admin address")
		default:
			// the clone gives every candidate the owner's address, so a re-attack
			// cannot tell the admin from a fee sink: bind only an admin-named var
			return nil, "", fmt.Errorf("fix: %d admin-named of %d package variables holding the admin address (%s): no automatic fix", len(named), len(cands), strings.Join(cands, ", "))
		}
		at := off(decl.Body.Lbrace) + 1
		if guardPath == "" { // inline mode: Onyx's approver parks p/ packages that take a realm value
			line := fmt.Sprintf("%s(%s, %s)", InlineGuardName, admin, cur)
			src = src[:at] + "\n\t" + line + src[at:]
			if !strings.Contains(src, "func "+InlineGuardName+"(") {
				src = strings.TrimRight(src, "\n") + "\n" + inlineGuardSrc
			}
			out[file] = src
			return out, fmt.Sprintf("%s: first statement %s (p/whogoes.MustBeCaller, inlined)", fn, line), nil
		}
		line := fmt.Sprintf("whogoes.MustBeCaller(%s, %s)", admin, cur)
		src = src[:at] + "\n\t" + line + src[at:]
		if !strings.Contains(src, strconv.Quote(guardPath)) {
			i := strings.Index(src, "\npackage ")
			j := 0
			if strings.HasPrefix(src, "package ") {
				i = -1
			}
			if i >= 0 {
				j = i + 1
			}
			k := strings.Index(src[j:], "\n") + j
			src = src[:k+1] + "\nimport " + strconv.Quote(guardPath) + "\n" + src[k+1:]
		}
		out[file] = src
		return out, fmt.Sprintf("%s: first statement %s", fn, line), nil
	}
	return nil, "", fmt.Errorf("fix: no automatic fix for class %q", class)
}

// InlineGuardName is the realm-local copy of p/whogoes.MustBeCaller that Fix
// appends in inline mode (guardPath ""). Its panic texts are the package's, so
// a refusal reads the same either way.
const InlineGuardName = "wgtMustBeCaller"

const inlineGuardSrc = `
// wgtMustBeCaller is p/whogoes.MustBeCaller, inlined by wgt fix: Onyx's package
// approver parks p/ packages whose functions take a realm value.
func wgtMustBeCaller(want address, rlm realm) {
	if !rlm.IsCurrent() {
		panic("whogoes: refused: stale realm value")
	}
	if rlm.Previous().Address() != want {
		panic("whogoes: refused: not the caller")
	}
}
`

func dropImport(src, alias, path string) string {
	q := strconv.Quote(path)
	lines := strings.Split(src, "\n")
	var keep []string
	for _, l := range lines {
		t := strings.TrimSpace(l)
		if t == q || t == "import "+q || t == alias+" "+q || t == "import "+alias+" "+q {
			continue
		}
		keep = append(keep, l)
	}
	return strings.Join(keep, "\n")
}

// usesIdent reports whether src still has a selector on the import name
// (alias.X) — an AST walk, so "sort." never counts as a use of "rt".
func usesIdent(src, name string) bool {
	_, parsed, err := analyze.Parse(map[string]string{"f.gno": src})
	if err != nil {
		return true // keep the import: the typecheck will say why
	}
	used := false
	for _, f := range parsed {
		ast.Inspect(f, func(n ast.Node) bool {
			if s, ok := n.(*ast.SelectorExpr); ok {
				if id, ok := s.X.(*ast.Ident); ok && id.Name == name {
					used = true
				}
			}
			return true
		})
	}
	return used
}
