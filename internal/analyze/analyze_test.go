package analyze

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/edycutjong/whogoes/internal/fetch"
)

func names(fs []Func) string {
	var s []string
	for _, f := range fs {
		n := f.Name
		if len(f.External) > 0 {
			n += "!"
		}
		s = append(s, n)
	}
	return strings.Join(s, ",")
}

func TestSamples(t *testing.T) {
	cases := map[string]struct{ rows, getters, other string }{
		"tabtoken":     {"SetAdmin,Mint,Transfer", "Admin,BalanceOf,TotalSupply", ""},
		"strongbox":    {"SetKeeper,Withdraw,SetMotto", "Keeper", ""},
		"noticeboard":  {"Post", "", "SetNotice"},
		"taproom":      {"SetBarkeep,SetPrice", "", ""},
		"ledgerbridge": {"Settle!,SetFee", "", ""},
	}
	for name, c := range cases {
		files, err := fetch.ReadDir("../../samples/" + name)
		if err != nil {
			t.Fatal(err)
		}
		r, err := Analyze(files)
		if err != nil {
			t.Fatal(err)
		}
		if got := names(r.Rows); got != c.rows {
			t.Errorf("%s rows: %s want %s", name, got, c.rows)
		}
		if got := names(r.Getters); got != c.getters {
			t.Errorf("%s getters: %s want %s", name, got, c.getters)
		}
		if got := names(r.OtherExport); got != c.other {
			t.Errorf("%s other: %s want %s", name, got, c.other)
		}
		if !r.HasRender || len(r.RenderExt) > 0 || len(r.InitExt) > 0 {
			t.Errorf("%s: render=%v renderExt=%v initExt=%v", name, r.HasRender, r.RenderExt, r.InitExt)
		}
	}
}

func TestTransitiveExternal(t *testing.T) {
	src := `package x

import "gno.land/r/other/realm"

var v = realm.Thing()

func init() { helper() }
func helper() { _ = realm.X }
func Indirect(cur realm) { helper() }
func Clean(cur realm) { _ = 1 }
func Render(p string) string { return "" }
`
	r, err := Analyze(map[string]string{"x.gno": src})
	if err != nil {
		t.Fatal(err)
	}
	if names(r.Rows) != "Indirect!,Clean" {
		t.Error(names(r.Rows))
	}
	if len(r.InitExt) != 1 || r.InitExt[0] != "gno.land/r/other/realm" {
		t.Errorf("init ext %v", r.InitExt)
	}
}

// go/parser parses every gno fixture in this
// repo (the P0a precheck realms, the guard package and its filetests, the
// samples, the guard test realms).
func TestParsesRepoGno(t *testing.T) {
	n := 0
	for _, root := range []string{"../../evidence/precheck/realms", "../../gno", "../../samples"} {
		filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, ".gno") {
				return err
			}
			b, _ := os.ReadFile(p)
			name := "x.gno" // parse test files too
			if _, _, err := Parse(map[string]string{name: string(b)}); err != nil {
				t.Errorf("%s: %v", p, err)
			}
			n++
			return nil
		})
	}
	if n < 30 {
		t.Errorf("only %d files parsed", n)
	}
	t.Logf("parsed %d .gno files", n)
}

// A non-crossing exported function that writes package state is never a
// getter (it would be read for the fingerprint and silently never probed).
func TestMutatingGettersAreBorrowCandidates(t *testing.T) {
	src := `package x

var count int
var owner address
var names = map[string]bool{}

func Count() int                 { return count }
func Increment() int             { count++; return count }
func SetOwner(a address) bool    { owner = a; return true }
func Owner() address             { return owner }
func Forget(k string)            { delete(names, k) }
func Bump() int                  { return inc() }
func inc() int                   { count += 1; return count }
func IsOwner(a address) bool     { return a == owner }
`
	r, err := Analyze(map[string]string{"x.gno": src})
	if err != nil {
		t.Fatal(err)
	}
	if got := names(r.Getters); got != "Count,IsOwner,Owner" {
		t.Errorf("getters %s", got)
	}
	if got := names(r.OtherExport); got != "Increment,SetOwner,Forget,Bump" {
		t.Errorf("borrow candidates %s", got)
	}
	for _, f := range r.OtherExport {
		if !f.Writes {
			t.Errorf("%s: writes=false", f.Name)
		}
	}
}

// QA r2: writes through a method receiver, an alias, clear or copy.
func TestIndirectWrites(t *testing.T) {
	src := `package x

type Store struct{ n int; m map[string]int }

func (x *Store) Next()        { x.n++ }
func (x *Store) Save(k string) { x.m[k] = 1 }
func (x *Store) Peek() int    { return x.n }

var s Store
var tab = &Store{m: map[string]int{}}
var cache = map[string]int{}
var arr = []int{1, 2}

func Count() int  { s.Next(); return 1 }
func Sv() int     { tab.Save("x"); return 1 }
func Alias() int  { p := &s; p.n = 9; return 1 }
func Alias2() int { c := cache; c["a"] = 1; return 1 }
func Clr() int    { clear(cache); return 1 }
func Cp() int     { copy(arr, []int{3}); return 1 }
func Read() int   { return s.Peek() + len(cache) }
func Local() int  { c := cache; c = nil; _ = c; return 1 }
`
	r, err := Analyze(map[string]string{"x.gno": src})
	if err != nil {
		t.Fatal(err)
	}
	if got := names(r.Getters); got != "Local,Read" {
		t.Errorf("getters %s", got)
	}
	if got := names(r.OtherExport); got != "Count,Sv,Alias,Alias2,Clr,Cp" {
		t.Errorf("borrow candidates %s", got)
	}
}

// A dot-imported realm is called by bare names (SetAdmin(cross(cur), a)) the
// selector walk cannot attribute, so the package counts as reaching it from
// init: the audit greys it and never deploys a clone that would call the
// original (a2a r03).
func TestDotImportedRealmIsOpaque(t *testing.T) {
	src := `package x

import . "gno.land/r/other/token"

func Grab(cur realm, a address) { SetAdmin(cross(cur), a) }
func Render(p string) string { return "" }
`
	r, err := Analyze(map[string]string{"x.gno": src})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.InitExt) != 1 || r.InitExt[0] != "gno.land/r/other/token" {
		t.Errorf("dot-imported realm not treated as reached from init: %v", r.InitExt)
	}
	plain, _ := Analyze(map[string]string{"x.gno": "package x\n\nimport \"gno.land/p/nt/avl\"\n\nvar t = avl.NewTree()\n\nfunc F(cur realm) { t.Set(\"a\", 1) }\n"})
	if len(plain.InitExt) != 0 {
		t.Errorf("a p/ import must not count: %v", plain.InitExt)
	}
}
