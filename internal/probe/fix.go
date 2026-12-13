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

// adminName is how a variable that holds the admin reads (as in rewrite);
// adminExact is the whole name of one that is nothing else (admin, ownerAddr),
// never a fee sink or a share that merely contains the word (feeOwner). Neither
// names a sample's role: taproom's guard binds admin because SetBarkeep
// compares it, not because of its name.
var (
	adminName  = regexp.MustCompile(`(?i)admin|owner|keeper`)
	adminExact = regexp.MustCompile(`(?i)^(admin|owner|keeper)(addr|address)?$`)
)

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
	// A crossing function that never reads its realm value declares it "_",
	// the idiomatic shape of an OriginCaller check (func SetAdmin(_ realm, …)).
	// "_" cannot be read, so the fix names the parameter "cur" (the only other
	// name Gno accepts for it) before using it. The rename sits before the body,
	// so it runs after the body edits (their offsets are later) and before any
	// import edit (those are earlier).
	nameAt, renamed := -1, ""
	if cur == "_" {
		if usesName(decl, "cur") {
			return nil, "", fmt.Errorf("fix: %s declares its realm parameter _ and uses the name cur for something else: no automatic fix", fn)
		}
		nameAt, cur, renamed = off(decl.Type.Params.List[0].Names[0].Pos()), "cur", " (realm parameter _ named cur)"
	}
	nameCur := func(s string) string {
		if nameAt < 0 {
			return s
		}
		return s[:nameAt] + cur + s[nameAt+1:]
	}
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
		src = nameCur(src)
		if !usesIdent(src, alias) {
			src = dropImport(src, alias, "chain/runtime/unsafe")
		}
		out[file] = src
		return out, fmt.Sprintf("%s: unsafe.OriginCaller() → %s.Previous().Address() (%d site(s))%s", fn, cur, len(spans), renamed), nil
	case strings.HasPrefix(class, "realm-trust"):
		// Every package-level var/const initialised to exactly the owner's
		// address (address("…") or "…"), in sorted file order (never map order).
		// The guard binds the one the function's own caller check compares
		// (p.Address() != admin) when exactly one is; when none is, the one whose
		// name reads as the admin when exactly one does and its whole name is
		// an admin name; otherwise refuse: a guard bound to the wrong variable
		// would still be "verified" on a fresh clone, where every candidate
		// holds the owner (a2a r04, r07).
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
						if ownerLit(v, owner) && i < len(vs.Names) {
							cands = append(cands, vs.Names[i].Name)
							if adminName.MatchString(vs.Names[i].Name) {
								named = append(named, vs.Names[i].Name)
							}
						}
					}
				}
			}
		}
		cmp := compared(decl, cands)
		admin := ""
		switch {
		case len(cmp) == 1:
			admin = cmp[0]
		case len(cands) == 0:
			return nil, "", fmt.Errorf("fix: no package variable holds the admin address")
		case len(cmp) == 0 && len(named) == 1 && adminExact.MatchString(named[0]):
			admin = named[0]
		default:
			// the clone gives every candidate the owner's address, so a re-attack
			// cannot tell the admin from a fee sink: bind only what the function
			// compares, or a lone var named as nothing but the admin
			return nil, "", fmt.Errorf("fix: %d admin-named and %d compared of %d package variables holding the admin address (%s): no automatic fix",
				len(named), len(cmp), len(cands), strings.Join(cands, ", "))
		}
		at := off(decl.Body.Lbrace) + 1
		// the guard is a statement of its own line, also in a one-line body
		end := "\n"
		if strings.HasPrefix(strings.TrimLeft(src[at:], " \t"), "\n") {
			end = ""
		}
		if guardPath == "" { // inline mode: p/whogoes stayed inert on onyx-1 (inferred cause: p/ packages that take a realm value are parked)
			line := fmt.Sprintf("%s(%s, %s)", InlineGuardName, admin, cur)
			src = nameCur(src[:at] + "\n\t" + line + end + src[at:])
			if !strings.Contains(src, "func "+InlineGuardName+"(") {
				src = strings.TrimRight(src, "\n") + "\n" + inlineGuardSrc
			}
			out[file] = src
			return out, fmt.Sprintf("%s: first statement %s (p/whogoes.MustBeCaller, inlined)%s", fn, line, renamed), nil
		}
		line := fmt.Sprintf("whogoes.MustBeCaller(%s, %s)", admin, cur)
		src = nameCur(src[:at] + "\n\t" + line + end + src[at:])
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
		return out, fmt.Sprintf("%s: first statement %s%s", fn, line, renamed), nil
	}
	return nil, "", fmt.Errorf("fix: no automatic fix for class %q", class)
}

// usesName reports whether any identifier in fn's declaration (a parameter, a
// local, or a package-level name the body reads) is name: naming the realm
// parameter so would redeclare or shadow it.
func usesName(fn *ast.FuncDecl, name string) bool {
	found := false
	ast.Inspect(fn, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && id.Name == name {
			found = true
		}
		return !found
	})
	return found
}

// InlineGuardName is the realm-local copy of p/whogoes.MustBeCaller that Fix
// appends in inline mode (guardPath ""). Its panic texts are the package's, so
// a refusal reads the same either way.
const InlineGuardName = "wgtMustBeCaller"

const inlineGuardSrc = `
// wgtMustBeCaller is p/whogoes.MustBeCaller, inlined by wgt fix: p/whogoes
// stayed inert on onyx-1, so the guard ships inside the realm.
func wgtMustBeCaller(want address, rlm realm) {
	if !rlm.IsCurrent() {
		panic("whogoes: refused: stale realm value")
	}
	if rlm.Previous().Address() != want {
		panic("whogoes: refused: not the caller")
	}
}
`

// dropImport removes the import of path from src: the whole declaration when
// it is the only spec (import "x" or import ( "x" )), else the spec's line with
// its trailing comment. It works on the AST, so an aliased, commented or
// one-line import is found the same way; on a parse error src is unchanged
// and the typecheck says why.
func dropImport(src, alias, path string) string {
	fset, parsed, err := analyze.Parse(map[string]string{"f.gno": src})
	if err != nil {
		return src
	}
	off := func(p token.Pos) int { return fset.Position(p).Offset }
	for _, f := range parsed {
		for _, d := range f.Decls {
			g, ok := d.(*ast.GenDecl)
			if !ok || g.Tok != token.IMPORT {
				continue
			}
			for _, sp := range g.Specs {
				is := sp.(*ast.ImportSpec)
				if p, _ := strconv.Unquote(is.Path.Value); p != path {
					continue
				}
				from, to := off(is.Pos()), off(is.End())
				if is.Comment != nil {
					to = off(is.Comment.End())
				}
				if len(g.Specs) == 1 {
					from, to = off(g.Pos()), off(g.End())
				}
				// take the whole line when nothing else is on it
				ls := strings.LastIndexByte(src[:from], '\n') + 1
				le := strings.IndexByte(src[to:], '\n')
				if le < 0 {
					le = len(src) - to
				}
				if strings.TrimSpace(src[ls:from]) == "" && strings.TrimSpace(src[to:to+le]) == "" {
					from, to = ls, to+le
					if to < len(src) {
						to++
					}
				}
				return src[:from] + src[to:]
			}
		}
	}
	return src
}

// ownerLit reports whether v is exactly the owner's address: address("g1…")
// or the bare string literal, never a struct, slice or call that contains it.
func ownerLit(v ast.Expr, owner string) bool {
	if c, ok := v.(*ast.CallExpr); ok && len(c.Args) == 1 {
		if id, ok := c.Fun.(*ast.Ident); ok && id.Name == "address" {
			v = c.Args[0]
		}
	}
	bl, ok := v.(*ast.BasicLit)
	if !ok || bl.Kind != token.STRING {
		return false
	}
	s, _ := strconv.Unquote(bl.Value)
	return s == owner
}

// compared lists the candidates that fn's body compares with an address read
// from a realm value (x.Address() == v or v != x.Address()): the variable its
// own caller check trusts.
func compared(fn *ast.FuncDecl, cands []string) []string {
	is := map[string]bool{}
	for _, c := range cands {
		is[c] = true
	}
	seen := map[string]bool{}
	var out []string
	addrCall := func(e ast.Expr) bool {
		c, ok := e.(*ast.CallExpr)
		if !ok || len(c.Args) != 0 {
			return false
		}
		s, ok := c.Fun.(*ast.SelectorExpr)
		return ok && s.Sel.Name == "Address"
	}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		b, ok := n.(*ast.BinaryExpr)
		if !ok || (b.Op != token.EQL && b.Op != token.NEQ) {
			return true
		}
		for _, pair := range [][2]ast.Expr{{b.X, b.Y}, {b.Y, b.X}} {
			if id, ok := pair[1].(*ast.Ident); ok && addrCall(pair[0]) && is[id.Name] && !seen[id.Name] {
				seen[id.Name] = true
				out = append(out, id.Name)
			}
		}
		return true
	})
	sort.Strings(out)
	return out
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
