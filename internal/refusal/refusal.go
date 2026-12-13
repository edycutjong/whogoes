// Package refusal decides, before any transaction, what kind of refusal each
// panic(…) call site in a package is:
//
//   - identity: the branch that reaches the panic is decided by a caller
//     predicate — a caller value (cur.Previous(), unsafe.OriginCaller(),
//     unsafe.PreviousRealm(), or a local assigned from one, and its .Address()
//     / .PkgPath()) compared with == / != ; a predicate method on it (IsUser,
//     IsUserCall, IsUserRun, IsCode, IsCurrent, IsEphemeral); or a boolean
//     membership test keyed by a caller value (allowlist.Has(caller) on a
//     package-level container that is not provably a record, !allowed[caller],
//     or _, ok := m[caller]; !ok when m is provably a SET: a package map of
//     bool / struct{} values, or a tree only ever Set to true / struct{}{}).
//   - precondition: any other check, including a caller-keyed value compared
//     as a quantity (balances[caller] < n) or a missing entry in a provable
//     RECORD container (_, ok := balances[caller]; a tree Set to amounts):
//     the caller lacked something, no guard refused it. A comma-ok lookup in a
//     container the walk cannot type, and a Has(caller) on a parameter, local,
//     imported value or field, are unclassified.
//   - unclassified: the walk cannot decide (mixed caller and non-caller
//     conditions, an address parameter compared with no knowledge of where it
//     came from, an unconditional panic, a caller value used another way).
//     A panic after `if c { …; return }` in the same block is decided by c.
//
// Only identity refusals may ever be shown as TURNED AWAY. The rule errs
// toward neutral, never toward a stamp.
package refusal

import (
	"go/ast"
	"go/token"
	"sort"
	"strconv"
	"strings"

	"github.com/edycutjong/whogoes/internal/analyze"
)

const (
	Identity     = "identity"
	Precondition = "precondition"
	Unclassified = "unclassified"
)

// Site is one panic(…) call site.
type Site struct {
	Func    string `json:"func"`
	File    string `json:"file"`
	Line    int    `json:"line"`
	Message string `json:"message"`          // constant text ("" when dynamic)
	Prefix  bool   `json:"prefix,omitempty"` // Message is only the constant prefix
	// Dynamic: the message has no constant text at all (panic(x)); such a
	// site can never be matched by text, only by its panic frame.
	Dynamic bool   `json:"dynamic,omitempty"`
	Kind    string `json:"kind"`
	Why     string `json:"why"`
}

// Sites returns every panic call site in the package, in file/line order.
func Sites(files map[string]string) ([]Site, error) {
	fset, parsed, err := analyze.Parse(files)
	if err != nil {
		return nil, err
	}
	consts := map[string]string{}
	for _, f := range parsed {
		for _, d := range f.Decls {
			g, ok := d.(*ast.GenDecl)
			if !ok || g.Tok != token.CONST {
				continue
			}
			for _, s := range g.Specs {
				vs := s.(*ast.ValueSpec)
				for i, n := range vs.Names {
					if i < len(vs.Values) {
						if bl, ok := vs.Values[i].(*ast.BasicLit); ok && bl.Kind == token.STRING {
							consts[n.Name], _ = strconv.Unquote(bl.Value)
						}
					}
				}
			}
		}
	}
	containers := containerKinds(parsed)
	ownHas := ownMembership(parsed)
	var out []Site
	for _, name := range sortedFiles(parsed) {
		f := parsed[name]
		aliases := callerPkgs(f)
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}
			w := &walker{fset: fset, consts: consts, pkgs: aliases, fn: fd, file: name,
				realmVars: map[string]bool{}, callerVals: map[string]bool{}, addrParams: map[string]bool{}, flags: map[string]bool{},
				txArgs: map[string]bool{}, boolKind: map[string]string{}, containers: containers, flagSrc: map[string]string{},
				imports: importNames(f), ownHas: ownHas}
			w.params(fd.Type.Params)
			w.rebound = reboundNames(fd)
			w.collectLocals(fd.Body)
			w.walk(fd.Body, nil)
			out = append(out, w.sites...)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].File != out[j].File {
			return out[i].File < out[j].File
		}
		return out[i].Line < out[j].Line
	})
	return out, nil
}

// containerKinds types the package-level containers a caller-keyed lookup can
// hit: "set" when membership is the whole value (map[K]bool, map[K]struct{},
// or a tree whose every X.Set(k, v) stores true / struct{}{}), "record" when an
// entry carries data (any other map value type, or a tree Set to anything
// else). Containers it cannot see are absent, and their lookups stay
// unclassified: an account map is not an allowlist.
func containerKinds(parsed map[string]*ast.File) map[string]string {
	kinds := map[string]string{}
	mapKind := func(t ast.Expr) string {
		mt, ok := unparen(t).(*ast.MapType)
		if !ok {
			return ""
		}
		switch v := mt.Value.(type) {
		case *ast.Ident:
			if v.Name == "bool" {
				return "set"
			}
		case *ast.StructType:
			if v.Fields == nil || len(v.Fields.List) == 0 {
				return "set"
			}
		}
		return "record"
	}
	setVal := func(e ast.Expr) bool {
		switch v := unparen(e).(type) {
		case *ast.Ident:
			return v.Name == "true"
		case *ast.CompositeLit:
			st, ok := v.Type.(*ast.StructType)
			return ok && (st.Fields == nil || len(st.Fields.List) == 0) && len(v.Elts) == 0
		}
		return false
	}
	pkgVars := map[string]bool{}
	for _, f := range parsed {
		for _, d := range f.Decls {
			g, ok := d.(*ast.GenDecl)
			if !ok || g.Tok != token.VAR {
				continue
			}
			for _, sp := range g.Specs {
				vs := sp.(*ast.ValueSpec)
				for i, n := range vs.Names {
					pkgVars[n.Name] = true
					k := ""
					if vs.Type != nil {
						k = mapKind(vs.Type)
					}
					if k == "" && i < len(vs.Values) {
						switch v := unparen(vs.Values[i]).(type) {
						case *ast.CompositeLit:
							k = mapKind(v.Type)
						case *ast.CallExpr:
							if id, ok := v.Fun.(*ast.Ident); ok && id.Name == "make" && len(v.Args) > 0 {
								k = mapKind(v.Args[0])
							}
						}
					}
					if k != "" {
						kinds[n.Name] = k
					}
				}
			}
		}
	}
	votes := map[string]string{}
	for _, f := range parsed {
		ast.Inspect(f, func(x ast.Node) bool {
			c, ok := x.(*ast.CallExpr)
			if !ok || len(c.Args) != 2 {
				return true
			}
			sel, ok := c.Fun.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "Set" {
				return true
			}
			id, ok := unparen(sel.X).(*ast.Ident)
			if !ok || !pkgVars[id.Name] || kinds[id.Name] != "" && votes[id.Name] == "" {
				return true // a typed map, or not a package-level container
			}
			if !setVal(c.Args[1]) {
				votes[id.Name] = "record"
			} else if votes[id.Name] == "" {
				votes[id.Name] = "set"
			}
			return true
		})
	}
	for n, k := range votes {
		kinds[n] = k
	}
	return kinds
}

func sortedFiles(m map[string]*ast.File) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// callerPkgs maps local import names of the packages that expose the
// transaction-origin / previous-realm functions.
func callerPkgs(f *ast.File) map[string]bool {
	m := map[string]bool{}
	for _, im := range f.Imports {
		p, _ := strconv.Unquote(im.Path.Value)
		if p == "chain/runtime/unsafe" || p == "chain/runtime" || p == "std" {
			name := p[strings.LastIndex(p, "/")+1:]
			if im.Name != nil {
				name = im.Name.Name
			}
			m[name] = true
		}
	}
	return m
}

type walker struct {
	fset       *token.FileSet
	consts     map[string]string
	pkgs       map[string]bool
	fn         *ast.FuncDecl
	file       string
	realmVars  map[string]bool   // parameters of type realm
	callerVals map[string]bool   // locals holding a caller value or its address/path
	addrParams map[string]bool   // address parameters (origin unknown)
	txArgs     map[string]bool   // parameters of a crossing function: chosen by whoever sends the tx
	flags      map[string]bool   // comma-ok results of a caller-keyed lookup
	flagSrc    map[string]string // comma-ok result → the container it looked up ("" when not a plain name)
	containers map[string]string // package-level container → "set" | "record" (see containerKinds)
	boolKind   map[string]string // boolean locals built from a caller value: the kind of their expression
	imports    []string          // the walked file's import names (last path element or alias)
	rebound    map[string]bool   // names bound twice, or assigned with = / op= / ++, in this function
	plain      map[string]bool   // parameters of a non-crossing function (its caller's code chose them)
	ownHas     map[string]bool   // package vars whose type is declared here with its own Has-like method
	sites      []Site
}

// ownMembership lists the package-level vars whose type is declared in this
// package and carries a method named like a membership test (book.Has). What
// such a method checks is the package's own code, which the walk does not
// read: it may be a balance, not a list (Opus a2a r08). An imported container
// (avl.Tree, the A5 allowlist) keeps its meaning.
func ownMembership(parsed map[string]*ast.File) map[string]bool {
	typeName := func(e ast.Expr) string {
		e = unparen(e)
		if u, ok := e.(*ast.UnaryExpr); ok && u.Op == token.AND {
			e = unparen(u.X)
		}
		if st, ok := e.(*ast.StarExpr); ok {
			e = unparen(st.X)
		}
		if cl, ok := e.(*ast.CompositeLit); ok {
			e = cl.Type
		}
		if id, ok := e.(*ast.Ident); ok {
			return id.Name
		}
		return ""
	}
	types := map[string]bool{}
	for _, f := range parsed {
		for _, d := range f.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok && fd.Recv != nil && len(fd.Recv.List) == 1 && membership[fd.Name.Name] {
				if t := typeName(fd.Recv.List[0].Type); t != "" {
					types[t] = true
				}
			}
		}
	}
	out := map[string]bool{}
	if len(types) == 0 {
		return out
	}
	for _, f := range parsed {
		for _, d := range f.Decls {
			gd, ok := d.(*ast.GenDecl)
			if !ok || gd.Tok != token.VAR {
				continue
			}
			for _, sp := range gd.Specs {
				vs := sp.(*ast.ValueSpec)
				for i, n := range vs.Names {
					t := ""
					if vs.Type != nil {
						t = typeName(vs.Type)
					} else if i < len(vs.Values) {
						t = typeName(vs.Values[i])
					}
					if types[t] {
						out[n.Name] = true
					}
				}
			}
		}
	}
	return out
}

// localName: name is declared inside the function being walked (a parameter,
// a result, a := or var local), so it is not a package-level container.
func (w *walker) localName(name string) bool {
	for _, fl := range []*ast.FieldList{w.fn.Recv, w.fn.Type.Params, w.fn.Type.Results} {
		if fl == nil {
			continue
		}
		for _, f := range fl.List {
			for _, n := range f.Names {
				if n.Name == name {
					return true
				}
			}
		}
	}
	found := false
	ast.Inspect(w.fn.Body, func(x ast.Node) bool {
		switch d := x.(type) {
		case *ast.AssignStmt:
			if d.Tok == token.DEFINE {
				for _, l := range d.Lhs {
					if id, ok := l.(*ast.Ident); ok && id.Name == name {
						found = true
					}
				}
			}
		case *ast.ValueSpec:
			for _, n := range d.Names {
				if n.Name == name {
					found = true
				}
			}
		case *ast.RangeStmt:
			for _, e := range []ast.Expr{d.Key, d.Value} {
				if id, ok := e.(*ast.Ident); ok && id.Name == name && d.Tok == token.DEFINE {
					found = true
				}
			}
		}
		return !found
	})
	return found
}

// imported: name is an import of the walked file (pkg.Has(caller) is a call
// into another package, not a lookup in a container of this one).
func (w *walker) imported(name string) bool {
	for _, im := range w.imports {
		if im == name {
			return true
		}
	}
	return false
}

func (w *walker) params(fl *ast.FieldList) {
	if fl == nil {
		return
	}
	crossing := len(fl.List) > 0 && analyze.IsRealmType(fl.List[0].Type)
	for i, f := range fl.List {
		if crossing && i > 0 {
			for _, n := range f.Names {
				w.txArgs[n.Name] = true
			}
		}
		if !crossing && !analyze.IsRealmType(f.Type) {
			if w.plain == nil {
				w.plain = map[string]bool{}
			}
			for _, n := range f.Names {
				w.plain[n.Name] = true
			}
		}
		for _, n := range f.Names {
			if analyze.IsRealmType(f.Type) {
				w.realmVars[n.Name] = true
			}
			if id, ok := f.Type.(*ast.Ident); ok && id.Name == "address" {
				w.addrParams[n.Name] = true
			}
		}
	}
}

// collectLocals marks locals assigned from a caller value (to a fixpoint, so
// p := cur.Previous(); a := p.Address() marks both).
func (w *walker) collectLocals(body *ast.BlockStmt) {
	for changed := true; changed; {
		changed = false
		mark := func(m map[string]bool, id *ast.Ident) {
			if id != nil && id.Name != "_" && !m[id.Name] {
				m[id.Name] = true
				changed = true
			}
		}
		ast.Inspect(body, func(x ast.Node) bool {
			switch s := x.(type) {
			case *ast.AssignStmt:
				if len(s.Lhs) == 2 && len(s.Rhs) == 1 { // _, ok := m[caller]
					if ix, ok := s.Rhs[0].(*ast.IndexExpr); ok && w.isCaller(ix.Index) {
						if id, ok := s.Lhs[1].(*ast.Ident); ok {
							mark(w.flags, id)
							if c, ok := unparen(ix.X).(*ast.Ident); ok && id.Name != "_" {
								w.flagSrc[id.Name] = c.Name
							}
						}
					}
				}
				if len(s.Lhs) == len(s.Rhs) {
					for i, r := range s.Rhs {
						id, ok := s.Lhs[i].(*ast.Ident)
						if !ok {
							continue
						}
						switch {
						case w.isCaller(r):
							mark(w.callerVals, id)
						case s.Tok != token.DEFINE:
							// only new locals are tracked: `admin = a` must not taint a package var
						case w.isTxArg(r): // t := who; address(who): still the sender's choice
							mark(w.txArgs, id)
						case w.mentionsCaller(r) && w.boolKind[id.Name] == "":
							// ok := caller == admin; isAdm := admins[caller]
							k, _ := w.condKind([]ast.Expr{r})
							w.boolKind[id.Name] = k
							changed = true
						}
					}
				}
			case *ast.ValueSpec: // var x = v is x := v
				for i, n := range s.Names {
					if i >= len(s.Values) {
						continue
					}
					switch v := s.Values[i]; {
					case w.isCaller(v):
						mark(w.callerVals, n)
					case w.isTxArg(v):
						mark(w.txArgs, n)
					case w.mentionsCaller(v) && w.boolKind[n.Name] == "":
						k, _ := w.condKind([]ast.Expr{v})
						w.boolKind[n.Name] = k
						changed = true
					}
				}
			}
			return true
		})
	}
}

// isCaller: e is a caller value, or the .Address() / .PkgPath() of one.
func (w *walker) isCaller(e ast.Expr) bool {
	e = unparen(e)
	switch x := e.(type) {
	case *ast.Ident:
		return w.callerVals[x.Name]
	case *ast.CallExpr:
		sel, ok := x.Fun.(*ast.SelectorExpr)
		if !ok {
			return false
		}
		if id, ok := sel.X.(*ast.Ident); ok && w.pkgs[id.Name] {
			switch sel.Sel.Name {
			case "OriginCaller", "PreviousRealm", "CallerAt":
				return true
			}
		}
		switch sel.Sel.Name {
		case "Previous":
			return w.isRealmVal(sel.X) || w.isCaller(sel.X)
		case "Address", "PkgPath":
			return w.isCaller(sel.X)
		}
	}
	return false
}

func (w *walker) isRealmVal(e ast.Expr) bool {
	id, ok := unparen(e).(*ast.Ident)
	return ok && w.realmVars[id.Name]
}

func unparen(e ast.Expr) ast.Expr {
	for {
		p, ok := e.(*ast.ParenExpr)
		if !ok {
			return e
		}
		e = p.X
	}
}

// mentionsCaller: e contains a caller value anywhere.
func (w *walker) mentionsCaller(e ast.Expr) bool {
	found := false
	ast.Inspect(e, func(x ast.Node) bool {
		if ex, ok := x.(ast.Expr); ok && (w.isCaller(ex) || w.isRealmVal(ex)) {
			found = true
		}
		if id, ok := x.(*ast.Ident); ok && (w.flags[id.Name] || w.boolKind[id.Name] != "") {
			found = true
		}
		return !found
	})
	return found
}

var predicates = map[string]bool{"IsUser": true, "IsUserCall": true, "IsUserRun": true, "IsCode": true, "IsCurrent": true, "IsEphemeral": true}
var membership = map[string]bool{"Has": true, "Contains": true, "IsMember": true, "Includes": true, "Exists": true}

// leafKind classifies one boolean leaf of a condition.
func (w *walker) leafKind(e ast.Expr) (string, string) {
	e = unparen(e)
	// the walk keys locals by name, not by binding: a tracked name that is
	// bound twice or reassigned (ok := caller-keyed lookup, later
	// if ok := n <= max; x := caller; x = fee) may not mean here what it meant
	// where it was tracked, so its condition is never stamped (a2a r08)
	if n := w.reboundTracked(e); n != "" {
		return Unclassified, n + " is re-bound or reassigned in this function (the walk is not flow-sensitive)"
	}
	switch x := e.(type) {
	case *ast.BinaryExpr:
		switch x.Op {
		case token.EQL, token.NEQ:
			if w.isCaller(x.X) || w.isCaller(x.Y) {
				// A crossing function's own parameters are chosen by the
				// sender, so caller == arg is not a guard on who may act.
				if w.isTxArg(x.X) || w.isTxArg(x.Y) {
					return Unclassified, "caller compared with a transaction argument"
				}
				// a helper's own parameter (MustBeCaller(want, rlm)): identity
				// only if the audited function passes it a value the sender
				// did not choose; cmd/wgt checks that call site (SenderFed)
				if w.isPlainParam(x.X) || w.isPlainParam(x.Y) {
					return Identity, WhyCallerVsParam
				}
				return Identity, "caller compared"
			}
			if w.mentionsCaller(x.X) || w.mentionsCaller(x.Y) {
				if isIndexByCaller(w, x.X) || isIndexByCaller(w, x.Y) {
					return Precondition, "caller-keyed value compared"
				}
				return Unclassified, "caller used inside a comparison"
			}
			if w.isAddrParam(x.X) || w.isAddrParam(x.Y) {
				return Unclassified, "address parameter compared (origin unknown)"
			}
			return Precondition, "non-caller comparison"
		case token.LSS, token.GTR, token.LEQ, token.GEQ:
			if w.mentionsCaller(x) {
				return Precondition, "caller-keyed quantity"
			}
			return Precondition, "quantity check"
		}
	case *ast.CallExpr:
		if sel, ok := x.Fun.(*ast.SelectorExpr); ok {
			if predicates[sel.Sel.Name] && (w.isCaller(sel.X) || w.isRealmVal(sel.X)) {
				return Identity, "caller predicate " + sel.Sel.Name + "()"
			}
			if membership[sel.Sel.Name] && len(x.Args) == 1 && w.isCaller(x.Args[0]) {
				// a package allowlist (A5: !curators.Has(caller) is green) unless
				// the container is provably a record. A receiver that is no
				// package-level name (a parameter, a local, an imported value, a
				// field like st.accounts) cannot be typed: an account tree passed
				// in is "no account", not a guard, so it stays neutral (a2a r08)
				c, ok := unparen(sel.X).(*ast.Ident)
				if !ok || w.localName(c.Name) || w.imported(c.Name) {
					return Unclassified, "caller membership " + sel.Sel.Name + "() on a value the walk cannot type (not a package-level container)"
				}
				if w.ownHas[c.Name] {
					return Unclassified, "caller membership " + c.Name + "." + sel.Sel.Name + "() is this package's own method: the walk does not read what it checks"
				}
				if w.containers[c.Name] == "record" {
					return Precondition, "caller has no entry (" + c.Name + "." + sel.Sel.Name + "() on a record container)"
				}
				return Identity, "caller membership " + sel.Sel.Name + "()"
			}
		}
		if w.mentionsCaller(x) {
			return Unclassified, "call on a caller value"
		}
		return Precondition, "non-caller call"
	case *ast.IndexExpr:
		if w.isCaller(x.Index) {
			return Identity, "caller-keyed allowlist"
		}
	case *ast.Ident:
		if w.flags[x.Name] {
			switch w.containers[w.flagSrc[x.Name]] {
			case "set":
				return Identity, "caller-keyed set lookup"
			case "record":
				return Precondition, "caller has no entry (record lookup)"
			}
			return Unclassified, "caller-keyed lookup (set or record unknown)"
		}
		if k := w.boolKind[x.Name]; k != "" {
			return k, "boolean local built from the caller (" + k + ")"
		}
		if x.Name == "true" || x.Name == "false" {
			return Precondition, "constant"
		}
	}
	if w.mentionsCaller(e) {
		return Unclassified, "caller used another way"
	}
	return Precondition, "non-caller check"
}

func isIndexByCaller(w *walker, e ast.Expr) bool {
	ix, ok := unparen(e).(*ast.IndexExpr)
	return ok && w.isCaller(ix.Index)
}

// isTxArg: e contains a value the transaction's sender chose (a crossing
// function's parameter, or a local derived from one), anywhere inside it.
func (w *walker) isTxArg(e ast.Expr) bool {
	found := false
	ast.Inspect(e, func(x ast.Node) bool {
		if id, ok := x.(*ast.Ident); ok && w.txArgs[id.Name] {
			found = true
		}
		return !found
	})
	return found
}

func (w *walker) isAddrParam(e ast.Expr) bool {
	id, ok := unparen(e).(*ast.Ident)
	return ok && w.addrParams[id.Name]
}

func leaves(e ast.Expr) []ast.Expr {
	e = unparen(e)
	switch x := e.(type) {
	case *ast.BinaryExpr:
		if x.Op == token.LAND || x.Op == token.LOR {
			return append(leaves(x.X), leaves(x.Y)...)
		}
	case *ast.UnaryExpr:
		if x.Op == token.NOT {
			return leaves(x.X)
		}
	}
	return []ast.Expr{e}
}

// condKind: identity only if every leaf is identity; precondition only if
// no leaf is identity or unclassified; else unclassified.
func (w *walker) condKind(conds []ast.Expr) (string, string) {
	var why []string
	n, id, un := 0, 0, 0
	for _, c := range conds {
		for _, l := range leaves(c) {
			k, r := w.leafKind(l)
			n++
			why = append(why, r)
			switch k {
			case Identity:
				id++
			case Unclassified:
				un++
			}
		}
	}
	switch {
	case n > 0 && id == n:
		return Identity, strings.Join(why, "; ")
	case id == 0 && un == 0:
		return Precondition, strings.Join(why, "; ")
	}
	return Unclassified, strings.Join(why, "; ")
}

// walk descends statements, carrying the innermost deciding condition(s).
func (w *walker) walk(n ast.Node, cond []ast.Expr) {
	ast.Inspect(n, func(x ast.Node) bool {
		switch s := x.(type) {
		case *ast.BlockStmt:
			// A statement after `if c { …; return }` (no else) runs only when c
			// was false, so c decides whether a later panic is reached — the
			// guard-helper shape `if caller == admin { return }; panic(…)`.
			// Polarity does not change the kind; mixing with any non-caller
			// condition still makes the site unclassified.
			ctx := append([]ast.Expr{}, cond...)
			for _, st := range s.List {
				w.walk(st, ctx)
				if is, ok := st.(*ast.IfStmt); ok && is.Init == nil && is.Else == nil && endsInReturn(is.Body) {
					ctx = append(append([]ast.Expr{}, ctx...), is.Cond)
				}
			}
			return false
		case *ast.IfStmt:
			if s.Init != nil {
				w.walk(s.Init, cond)
			}
			// Every enclosing condition decides whether the panic is reached:
			// identity only if all of them are caller predicates.
			inner := append(append([]ast.Expr{}, cond...), s.Cond)
			w.walk(s.Body, inner)
			if s.Else != nil {
				w.walk(s.Else, inner)
			}
			return false
		case *ast.SwitchStmt:
			for _, c := range s.Body.List {
				cc := c.(*ast.CaseClause)
				var cs []ast.Expr
				if s.Tag == nil {
					cs = cc.List
				} else {
					for _, v := range cc.List {
						cs = append(cs, &ast.BinaryExpr{X: s.Tag, Op: token.EQL, Y: v})
					}
				}
				if len(cs) == 0 { // default clause: decided by the negation of the others
					for _, o := range s.Body.List {
						if oc := o.(*ast.CaseClause); oc != cc {
							for _, v := range oc.List {
								if s.Tag == nil {
									cs = append(cs, v)
								} else {
									cs = append(cs, &ast.BinaryExpr{X: s.Tag, Op: token.EQL, Y: v})
								}
							}
						}
					}
				}
				for _, st := range cc.Body {
					w.walk(st, append(append([]ast.Expr{}, cond...), cs...))
				}
			}
			return false
		case *ast.CallExpr:
			if id, ok := s.Fun.(*ast.Ident); ok && id.Name == "panic" && len(s.Args) == 1 {
				site := Site{Func: w.fn.Name.Name, File: w.file, Line: w.fset.Position(s.Pos()).Line}
				site.Message, site.Prefix = w.message(s.Args[0])
				site.Dynamic = site.Message == "" && !isEmptyLit(s.Args[0])
				if len(cond) == 0 {
					site.Kind, site.Why = Unclassified, "unconditional panic"
				} else {
					site.Kind, site.Why = w.condKind(cond)
				}
				w.sites = append(w.sites, site)
			}
		}
		return true
	})
}

// endsInReturn: the block's last statement is a return, so control never
// falls through to the statements after the if.
func endsInReturn(b *ast.BlockStmt) bool {
	if b == nil || len(b.List) == 0 {
		return false
	}
	_, ok := b.List[len(b.List)-1].(*ast.ReturnStmt)
	return ok
}

func isEmptyLit(e ast.Expr) bool {
	bl, ok := unparen(e).(*ast.BasicLit)
	return ok && bl.Kind == token.STRING && (bl.Value == `""` || bl.Value == "``")
}

// message returns the panic's constant text, or its constant prefix.
func (w *walker) message(e ast.Expr) (string, bool) {
	e = unparen(e)
	switch x := e.(type) {
	case *ast.BasicLit:
		if x.Kind == token.STRING {
			s, _ := strconv.Unquote(x.Value)
			return s, false
		}
	case *ast.Ident:
		if s, ok := w.consts[x.Name]; ok {
			return s, false
		}
	case *ast.BinaryExpr:
		if x.Op == token.ADD {
			l, lp := w.message(x.X)
			if lp || l == "" {
				return l, l != ""
			}
			r, rp := w.message(x.Y)
			if r == "" {
				return l, true
			}
			return l + r, rp
		}
	case *ast.CallExpr:
		if sel, ok := x.Fun.(*ast.SelectorExpr); ok && len(x.Args) > 0 {
			switch sel.Sel.Name {
			case "Sprintf", "Errorf":
				f, _ := w.message(x.Args[0])
				if i := strings.IndexByte(f, '%'); i >= 0 {
					return f[:i], true
				}
				return f, false
			case "New":
				return w.message(x.Args[0])
			}
		}
	}
	return "", false
}

// importNames lists the names a file's imports are referred to by.
func importNames(f *ast.File) []string {
	var out []string
	for _, im := range f.Imports {
		p, _ := strconv.Unquote(im.Path.Value)
		n := p[strings.LastIndex(p, "/")+1:]
		if im.Name != nil {
			n = im.Name.Name
		}
		out = append(out, n)
	}
	return out
}

// WhyCallerVsParam marks an identity site whose comparison is against the
// helper's own parameter: cmd/wgt keeps it identity only when the audited
// function does not feed that helper a value the transaction's sender chose.
const WhyCallerVsParam = "caller compared with a helper's parameter"

func (w *walker) isPlainParam(e ast.Expr) bool {
	id, ok := unparen(e).(*ast.Ident)
	return ok && w.plain[id.Name] && !w.rebound[id.Name]
}

// reboundTracked: the first name in e that the walk tracks toward a stamp (a
// caller value, a caller-keyed lookup flag, a caller-built boolean) and that
// is re-bound or reassigned in the function. Transaction arguments are left
// out: they only ever move a verdict to unclassified, so a re-bound one
// (p = strings.TrimSpace(p)) changes nothing.
func (w *walker) reboundTracked(e ast.Expr) string {
	found := ""
	ast.Inspect(e, func(x ast.Node) bool {
		id, ok := x.(*ast.Ident)
		if !ok || found != "" || !w.rebound[id.Name] {
			return found == ""
		}
		if w.callerVals[id.Name] || w.flags[id.Name] || w.boolKind[id.Name] != "" {
			found = id.Name
		}
		return false
	})
	return found
}

// reboundNames: names a function binds more than once (parameters, results,
// :=, var, range, closure parameters) or assigns after binding (=, op=, ++/--).
func reboundNames(fd *ast.FuncDecl) map[string]bool {
	count, out := map[string]int{}, map[string]bool{}
	bind := func(id *ast.Ident) {
		if id != nil && id.Name != "_" {
			count[id.Name]++
		}
	}
	fields := func(fl *ast.FieldList) {
		if fl == nil {
			return
		}
		for _, f := range fl.List {
			for _, n := range f.Names {
				bind(n)
			}
		}
	}
	fields(fd.Recv)
	fields(fd.Type.Params)
	fields(fd.Type.Results)
	ast.Inspect(fd.Body, func(x ast.Node) bool {
		switch s := x.(type) {
		case *ast.AssignStmt:
			for _, l := range s.Lhs {
				if id, ok := unparen(l).(*ast.Ident); ok {
					if s.Tok == token.DEFINE {
						bind(id)
					} else if id.Name != "_" {
						out[id.Name] = true
					}
				}
			}
		case *ast.ValueSpec:
			for _, n := range s.Names {
				bind(n)
			}
		case *ast.RangeStmt:
			for _, e := range []ast.Expr{s.Key, s.Value} {
				if id, ok := e.(*ast.Ident); ok {
					if s.Tok == token.DEFINE {
						bind(id)
					} else if id.Name != "_" {
						out[id.Name] = true
					}
				}
			}
		case *ast.IncDecStmt:
			if id, ok := unparen(s.X).(*ast.Ident); ok {
				out[id.Name] = true
			}
		case *ast.FuncLit:
			fields(s.Type.Params)
			fields(s.Type.Results)
		}
		return true
	})
	for n, c := range count {
		if c > 1 {
			out[n] = true
		}
	}
	return out
}

// SenderFed maps each crossing function to the helpers it passes a value the
// transaction's sender chose (one of its arguments, or a local built from
// one), followed through the package's own helpers: an in-package callee is
// keyed by its name, a call into an imported package by "<import path>.<Func>".
// A refusal at a WhyCallerVsParam site in a fed helper compares the caller
// with the sender's own choice, as caller == arg does in the function itself,
// so it is unclassified, never identity (a2a r08).
func SenderFed(files map[string]string) (map[string]map[string]bool, error) {
	_, parsed, err := analyze.Parse(files)
	if err != nil {
		return nil, err
	}
	decls := map[string]*ast.FuncDecl{}
	imports := map[*ast.File]map[string]string{}
	fileOf := map[*ast.FuncDecl]*ast.File{}
	for _, f := range parsed {
		im := map[string]string{}
		for _, spec := range f.Imports {
			p, _ := strconv.Unquote(spec.Path.Value)
			n := p[strings.LastIndex(p, "/")+1:]
			if spec.Name != nil {
				n = spec.Name.Name
			}
			im[n] = p
		}
		imports[f] = im
		for _, d := range f.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok && fd.Recv == nil && fd.Body != nil {
				decls[fd.Name.Name], fileOf[fd] = fd, f
			}
		}
	}
	// tainted names inside fd: the given parameters, then any local whose
	// right-hand side mentions a tainted name (to a fixpoint)
	taint := func(fd *ast.FuncDecl, seed map[string]bool) map[string]bool {
		t := map[string]bool{}
		for k := range seed {
			t[k] = true
		}
		for changed := true; changed; {
			changed = false
			ast.Inspect(fd.Body, func(x ast.Node) bool {
				var lhs []ast.Expr
				var rhs []ast.Expr
				switch s := x.(type) {
				case *ast.AssignStmt:
					lhs, rhs = s.Lhs, s.Rhs
				case *ast.ValueSpec:
					for _, n := range s.Names {
						lhs = append(lhs, n)
					}
					rhs = s.Values
				default:
					return true
				}
				hot := false
				for _, r := range rhs {
					if mentions(r, t) {
						hot = true
					}
				}
				if hot {
					for _, l := range lhs {
						if id, ok := unparen(l).(*ast.Ident); ok && id.Name != "_" && !t[id.Name] {
							t[id.Name], changed = true, true
						}
					}
				}
				return true
			})
		}
		return t
	}
	out := map[string]map[string]bool{}
	for name, fd := range decls {
		ps := fd.Type.Params
		if ps == nil || len(ps.List) == 0 || !analyze.IsRealmType(ps.List[0].Type) {
			continue
		}
		seed := map[string]bool{}
		for i, f := range ps.List {
			if i == 0 {
				continue
			}
			for _, n := range f.Names {
				seed[n.Name] = true
			}
		}
		fed := map[string]bool{}
		seen := map[string]bool{}
		var visit func(fd *ast.FuncDecl, hot map[string]bool)
		visit = func(fd *ast.FuncDecl, hot map[string]bool) {
			t := taint(fd, hot)
			ast.Inspect(fd.Body, func(x ast.Node) bool {
				c, ok := x.(*ast.CallExpr)
				if !ok {
					return true
				}
				var idx []int
				for i, a := range c.Args {
					if mentions(a, t) {
						idx = append(idx, i)
					}
				}
				if len(idx) == 0 {
					return true
				}
				switch fn := unparen(c.Fun).(type) {
				case *ast.Ident:
					g := decls[fn.Name]
					if g == nil {
						return true
					}
					fed[fn.Name] = true
					next := map[string]bool{}
					i := 0
					for _, f := range g.Type.Params.List {
						names := f.Names
						if len(names) == 0 {
							i++
							continue
						}
						for _, n := range names {
							for _, k := range idx {
								if k == i || (k > i && isVariadic(f)) {
									next[n.Name] = true
								}
							}
							i++
						}
					}
					key := fn.Name + "|" + strings.Join(sortedKeys(next), ",")
					if !seen[key] {
						seen[key] = true
						visit(g, next)
					}
				case *ast.SelectorExpr:
					if id, ok := fn.X.(*ast.Ident); ok {
						if p, ok := imports[fileOf[fd]][id.Name]; ok {
							fed[p+"."+fn.Sel.Name] = true
						}
					}
				}
				return true
			})
		}
		visit(fd, seed)
		out[name] = fed
	}
	return out, nil
}

// mentions: e uses one of the names in t.
func mentions(e ast.Expr, t map[string]bool) bool {
	hit := false
	ast.Inspect(e, func(x ast.Node) bool {
		if id, ok := x.(*ast.Ident); ok && t[id.Name] {
			hit = true
		}
		return !hit
	})
	return hit
}

func isVariadic(f *ast.Field) bool {
	_, ok := f.Type.(*ast.Ellipsis)
	return ok
}

func sortedKeys(m map[string]bool) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
