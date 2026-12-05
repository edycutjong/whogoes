// Package analyze reads a gno package's source with go/parser (gno is Go
// syntax: cross(cur) and realm parse as ordinary identifiers) and finds what
// the probe needs: rows (exported crossing functions), getters (exported
// non-crossing functions with zero arguments or one address), and which of
// them reach an imported r/ realm through the package's static call graph.
// A row that reaches another realm is never probed: its cells are grey
// external-realm and no transaction is sent for it.
package analyze

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"sort"
	"strconv"
	"strings"
)

type Param struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type Func struct {
	Name     string   `json:"name"`
	Params   []Param  `json:"params"`
	Results  []string `json:"results,omitempty"`
	External []string `json:"external_realms,omitempty"` // imported r/ paths reachable from here
	// Writes: the body (or a package function it reaches) may write package
	// state — a static over-approximation. A non-crossing exported function
	// that writes is a borrow candidate, never a getter.
	Writes bool `json:"writes,omitempty"`
	// Reach: package functions reachable from here (the refusal attributor
	// matches panic text only against sites in Reach + PkgCalls).
	Reach []string `json:"reach,omitempty"`
	// PkgCalls: imported gno.land/p/ functions reachable from here, "path.Func".
	PkgCalls []string `json:"pkg_calls,omitempty"`
	Line     int      `json:"line"`
	File     string   `json:"file"`
}

type Import struct {
	Path  string `json:"path"`
	Name  string `json:"name"`
	Realm bool   `json:"realm"`
}

type Report struct {
	Package     string   `json:"package"`
	Imports     []Import `json:"imports"`
	Rows        []Func   `json:"rows"`         // exported crossing functions, source order
	Getters     []Func   `json:"getters"`      // exported non-crossing, 0 args or 1 address
	OtherExport []Func   `json:"other_export"` // exported non-crossing, not getters: borrow candidates
	HasRender   bool     `json:"has_render"`
	RenderExt   []string `json:"render_external,omitempty"`
	InitExt     []string `json:"init_external,omitempty"`
}

// Parse parses every .gno file (tests excluded) into one file set.
func Parse(files map[string]string) (*token.FileSet, map[string]*ast.File, error) {
	fset := token.NewFileSet()
	out := map[string]*ast.File{}
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		if !strings.HasSuffix(n, ".gno") || strings.HasSuffix(n, "_test.gno") || strings.HasSuffix(n, "_filetest.gno") {
			continue
		}
		f, err := parser.ParseFile(fset, n, files[n], parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			return nil, nil, fmt.Errorf("parse %s: %w", n, err)
		}
		out[n] = f
	}
	if len(out) == 0 {
		return nil, nil, fmt.Errorf("no .gno files")
	}
	return fset, out, nil
}

func typeString(fset *token.FileSet, e ast.Expr) string {
	var b bytes.Buffer
	printer.Fprint(&b, fset, e)
	return b.String()
}

// IsRealmParam: the first parameter's type is the bare identifier realm.
func IsRealmType(e ast.Expr) bool {
	id, ok := e.(*ast.Ident)
	return ok && id.Name == "realm"
}

func params(fset *token.FileSet, fl *ast.FieldList) []Param {
	var out []Param
	if fl == nil {
		return out
	}
	for _, f := range fl.List {
		t := typeString(fset, f.Type)
		if len(f.Names) == 0 {
			out = append(out, Param{Name: "_", Type: t})
		}
		for _, n := range f.Names {
			out = append(out, Param{Name: n.Name, Type: t})
		}
	}
	return out
}

// Analyze builds the report.
func Analyze(files map[string]string) (*Report, error) {
	fset, parsed, err := Parse(files)
	if err != nil {
		return nil, err
	}
	r := &Report{}
	realmAlias := map[string]string{} // local import name -> r/ path
	var dotRealms []string            // r/ paths imported with "." (opaque to the walk)
	pureAlias := map[string]string{}  // local import name -> p/ path
	type node struct {
		decl *ast.FuncDecl
		file string
	}
	funcs := map[string]node{} // top-level funcs and methods ("T.M")
	methodNames := map[string][]string{}
	var order []string
	var pkgInits []ast.Node
	pkgVars := map[string]bool{}
	for _, fn := range sortedKeys(parsed) {
		f := parsed[fn]
		if r.Package == "" {
			r.Package = f.Name.Name
		}
		for _, im := range f.Imports {
			p, _ := strconv.Unquote(im.Path.Value)
			name := p[strings.LastIndex(p, "/")+1:]
			if im.Name != nil {
				name = im.Name.Name
			}
			isRealm := strings.HasPrefix(p, "gno.land/r/")
			r.Imports = append(r.Imports, Import{Path: p, Name: name, Realm: isRealm})
			if isRealm {
				realmAlias[name] = p
				if name == "." {
					// a dot-imported realm is called by bare names the selector walk
					// cannot see: treat the package as reaching it from init, so the
					// clone is never deployed and no tx can reach the original
					dotRealms = merge(dotRealms, []string{p})
				}
			}
			if strings.HasPrefix(p, "gno.land/p/") {
				pureAlias[name] = p
			}
		}
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				key := d.Name.Name
				if d.Recv != nil && len(d.Recv.List) > 0 {
					key = recvName(d.Recv.List[0].Type) + "." + d.Name.Name
					methodNames[d.Name.Name] = append(methodNames[d.Name.Name], key)
				}
				if key == "init" {
					key = fmt.Sprintf("init#%d", len(pkgInits))
					pkgInits = append(pkgInits, d)
				}
				funcs[key] = node{d, fn}
				order = append(order, key)
			case *ast.GenDecl:
				if d.Tok == token.VAR {
					pkgInits = append(pkgInits, d) // package-level initialisers run at deploy time
					for _, sp := range d.Specs {
						for _, n := range sp.(*ast.ValueSpec).Names {
							pkgVars[n.Name] = true
						}
					}
				}
			}
		}
	}
	// direct external refs and local edges per function
	writes := map[string]bool{}
	direct := map[string]map[string]bool{}
	edges := map[string]map[string]bool{}
	pcalls := map[string]map[string]bool{}
	scan := func(key string, n ast.Node) {
		direct[key], edges[key], pcalls[key] = map[string]bool{}, map[string]bool{}, map[string]bool{}
		// state = package vars, the method receiver (a method that writes its
		// receiver counts as a write wherever it is called from), and locals
		// aliasing package state (p := &v, c := m) — over-approximation.
		state := map[string]bool{}
		for v := range pkgVars {
			state[v] = true
		}
		if fd, ok := n.(*ast.FuncDecl); ok && fd.Recv != nil {
			for _, f := range fd.Recv.List {
				for _, nm := range f.Names {
					state[nm.Name] = true
				}
			}
		}
		for changed := true; changed; {
			changed = false
			ast.Inspect(n, func(x ast.Node) bool {
				if a, ok := x.(*ast.AssignStmt); ok && len(a.Lhs) == len(a.Rhs) {
					for i, r := range a.Rhs {
						if id, ok := a.Lhs[i].(*ast.Ident); ok && !state[id.Name] && state[rootIdent(stripAddr(r))] {
							state[id.Name], changed = true, true
						}
					}
				}
				return true
			})
		}
		ast.Inspect(n, func(x ast.Node) bool {
			switch x := x.(type) {
			case *ast.AssignStmt:
				if x.Tok != token.DEFINE {
					for _, l := range x.Lhs {
						if state[rootIdent(l)] && !isBareLocalRebind(l, pkgVars) {
							writes[key] = true
						}
					}
				}
			case *ast.IncDecStmt:
				if state[rootIdent(x.X)] {
					writes[key] = true
				}
			case *ast.SelectorExpr:
				if id, ok := x.X.(*ast.Ident); ok {
					if p, ok := realmAlias[id.Name]; ok {
						direct[key][p] = true
					}
					if p, ok := pureAlias[id.Name]; ok {
						pcalls[key][p+"."+x.Sel.Name] = true
					}
				}
				for _, m := range methodNames[x.Sel.Name] { // over-approximate: any same-named method
					edges[key][m] = true
				}
			case *ast.CallExpr:
				if id, ok := x.Fun.(*ast.Ident); ok {
					if _, ok := funcs[id.Name]; ok {
						edges[key][id.Name] = true
					}
					switch id.Name {
					case "delete", "clear", "copy":
						if len(x.Args) > 0 && state[rootIdent(x.Args[0])] {
							writes[key] = true
						}
					}
				}
				if sel, ok := x.Fun.(*ast.SelectorExpr); ok && state[rootIdent(sel.X)] && mutator(sel.Sel.Name) {
					writes[key] = true
				}
			case *ast.Ident: // function values passed around
				if _, ok := funcs[x.Name]; ok && x.Name != key {
					edges[key][x.Name] = true
				}
			}
			return true
		})
	}
	for k, n := range funcs {
		scan(k, n.decl)
	}
	for i, n := range pkgInits {
		if _, ok := n.(*ast.GenDecl); ok {
			scan(fmt.Sprintf("<vars#%d>", i), n)
		}
	}
	reach := func(start string) []string {
		seen := map[string]bool{}
		ext := map[string]bool{}
		var walk func(string)
		walk = func(k string) {
			if seen[k] {
				return
			}
			seen[k] = true
			for p := range direct[k] {
				ext[p] = true
			}
			for e := range edges[k] {
				walk(e)
			}
		}
		walk(start)
		return sortedKeys(ext)
	}
	reachAll := func(start string) (fns, pk []string) {
		seen := map[string]bool{}
		pc := map[string]bool{}
		var walk func(string)
		walk = func(k string) {
			if seen[k] {
				return
			}
			seen[k] = true
			for p := range pcalls[k] {
				pc[p] = true
			}
			for e := range edges[k] {
				walk(e)
			}
		}
		walk(start)
		delete(seen, start)
		return sortedKeys(seen), sortedKeys(pc)
	}
	reachWrites := func(start string) bool {
		seen := map[string]bool{}
		var walk func(string) bool
		walk = func(k string) bool {
			if seen[k] {
				return false
			}
			seen[k] = true
			if writes[k] {
				return true
			}
			for e := range edges[k] {
				if walk(e) {
					return true
				}
			}
			return false
		}
		return walk(start)
	}
	for _, k := range order {
		n := funcs[k]
		d := n.decl
		if strings.HasPrefix(k, "init#") {
			r.InitExt = merge(r.InitExt, reach(k))
			continue
		}
		if d.Recv != nil || !d.Name.IsExported() {
			continue
		}
		f := Func{Name: d.Name.Name, Params: params(fset, d.Type.Params), External: reach(k),
			Writes: reachWrites(k), Line: fset.Position(d.Pos()).Line, File: n.file}
		f.Reach, f.PkgCalls = reachAll(k)
		for _, p := range params(fset, d.Type.Results) {
			f.Results = append(f.Results, p.Type)
		}
		ps := d.Type.Params.List
		crossing := len(ps) > 0 && IsRealmType(ps[0].Type)
		switch {
		case d.Name.Name == "Render":
			r.HasRender = true
			r.RenderExt = f.External
		case crossing:
			r.Rows = append(r.Rows, f)
		case !f.Writes && len(f.Results) > 0 && (len(f.Params) == 0 || (len(f.Params) == 1 && f.Params[0].Type == "address")):
			r.Getters = append(r.Getters, f)
		default:
			r.OtherExport = append(r.OtherExport, f)
		}
	}
	for k := range direct {
		if strings.HasPrefix(k, "<vars#") {
			r.InitExt = merge(r.InitExt, reach(k))
		}
	}
	r.InitExt = merge(r.InitExt, dotRealms)
	sort.Slice(r.Getters, func(i, j int) bool { return r.Getters[i].Name < r.Getters[j].Name })
	return r, nil
}

// rootIdent returns the leftmost identifier of x, x.f, x[i], *x, (x).
func rootIdent(e ast.Expr) string {
	for {
		switch t := e.(type) {
		case *ast.Ident:
			return t.Name
		case *ast.SelectorExpr:
			e = t.X
		case *ast.IndexExpr:
			e = t.X
		case *ast.StarExpr:
			e = t.X
		case *ast.ParenExpr:
			e = t.X
		default:
			return ""
		}
	}
}

// stripAddr removes a leading & (p := &v aliases v).
func stripAddr(e ast.Expr) ast.Expr {
	if u, ok := e.(*ast.UnaryExpr); ok && u.Op == token.AND {
		return u.X
	}
	return e
}

// isBareLocalRebind: assigning a whole new value to a plain local alias
// (c = other) does not write package state; writing through it (c[k] = 1,
// p.n = 9) or to a package var does.
func isBareLocalRebind(l ast.Expr, pkgVars map[string]bool) bool {
	id, ok := l.(*ast.Ident)
	return ok && !pkgVars[id.Name]
}

// mutator: method names that change their receiver in common gno containers
// (avl trees, lists, sets, counters). Over-approximation by design.
func mutator(name string) bool {
	for _, p := range []string{"Set", "Delete", "Remove", "Append", "Push", "Pop", "Insert", "Add", "Inc", "Dec", "Put", "Update", "Clear", "Reset", "Store", "Mint", "Burn", "Transfer"} {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

func recvName(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.StarExpr:
		return recvName(t.X)
	case *ast.Ident:
		return t.Name
	case *ast.IndexExpr:
		return recvName(t.X)
	}
	return "?"
}

func merge(a, b []string) []string {
	m := map[string]bool{}
	for _, x := range append(a, b...) {
		m[x] = true
	}
	return sortedKeys(m)
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
