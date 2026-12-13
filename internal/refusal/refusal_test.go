package refusal

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/edycutjong/whogoes/internal/fetch"
)

func one(t *testing.T, src string) []Site {
	t.Helper()
	sites, err := Sites(map[string]string{"x.gno": src})
	if err != nil {
		t.Fatal(err)
	}
	return sites
}

const head = `package x

import "chain/runtime/unsafe"

var admin address
var balances = map[address]int64{}
var allowed = map[address]bool{}
var _ = unsafe.OriginCaller
`

// A5 locked fixtures: neither the classifier nor the
// blind oracle may relabel these.
func TestA5Locked(t *testing.T) {
	cases := []struct{ name, body, want string }{
		{"balance keyed by caller", `func F(cur realm, n int64) {
	if balances[cur.Previous().Address()] < n { panic("insufficient balance") }
}`, Precondition},
		{"caller != admin", `func F(cur realm) {
	if cur.Previous().Address() != admin { panic("unauthorized") }
}`, Identity},
		{"IsUserCall && Address != admin", `func F(cur realm) {
	p := cur.Previous()
	if p.IsUserCall() && p.Address() != admin { panic("only the landlord") }
}`, Identity},
		{"curators.Has allowlist", `func F(cur realm) {
	if !curators.Has(cur.Previous().Address()) { panic("not a curator") }
}`, Identity},
	}
	for _, c := range cases {
		s := one(t, head+c.body)
		if len(s) != 1 || s[0].Kind != c.want {
			t.Errorf("%s: got %+v, want one %s site", c.name, s, c.want)
		}
	}
}

func TestMoreShapes(t *testing.T) {
	cases := []struct{ name, body, want string }{
		{"origin caller", `func F(cur realm) { if unsafe.OriginCaller() != admin { panic("unauthorized (origin)") } }`, Identity},
		{"local sender quantity", `func F(cur realm, n int64) {
	sender := cur.Previous().Address()
	if balances[sender] < n { panic("insufficient balance") }
}`, Precondition},
		{"allowlist index", `func F(cur realm) { if !allowed[cur.Previous().Address()] { panic("no") } }`, Identity},
		{"comma ok", `func F(cur realm) {
	_, ok := allowed[cur.Previous().Address()]
	if !ok { panic("no") }
}`, Identity},
		{"else branch", `func F(cur realm) {
	if cur.Previous().Address() == admin { return } else { panic("no") }
}`, Identity},
		{"input check", `func F(cur realm, n int64) { if n <= 0 || n > 9 { panic("bad n") } }`, Precondition},
		{"mixed caller and input", `func F(cur realm, n int64) { if cur.Previous().Address() != admin || n <= 0 { panic("no") } }`, Unclassified},
		{"address param compared", `func check(a address) { if a != admin { panic("no") } }`, Unclassified},
		{"unconditional", `func F(cur realm) { panic("disabled") }`, Unclassified},
		{"origin after IsUserCall", `func F(cur realm) {
	p := cur.Previous()
	if !p.IsUserCall() || unsafe.OriginCaller() != admin { panic("keeper only") }
}`, Identity},
		{"pkgpath", `func F(cur realm) { if cur.Previous().PkgPath() != "gno.land/r/a/b" { panic("no") } }`, Identity},
		{"tagged switch on caller", `func F(cur realm) {
	switch cur.Previous().Address() {
	case admin:
	default:
		panic("no")
	}
}`, Identity},
		{"nested: precondition outside identity", `func F(cur realm, n int64) {
	caller := cur.Previous().Address()
	if balances[caller] < n {
		if caller != admin { panic("x") }
	}
}`, Unclassified},
		{"nested: identity inside identity", `func F(cur realm) {
	p := cur.Previous()
	if p.IsUserCall() {
		if p.Address() != admin { panic("x") }
	}
}`, Identity},
		{"caller vs tx argument", `func F(cur realm, to address) { if cur.Previous().Address() == to { panic("cannot send to self") } }`, Unclassified},
		{"guard helper param is not a tx argument", `func must(want address, rlm realm) { if rlm.Previous().Address() != want { panic("no") } }`, Identity},
		{"bool local from caller compare", `func F(cur realm) {
	ok := cur.Previous().Address() == admin
	if !ok { panic("no") }
}`, Identity},
		{"bool local from allowlist", `func F(cur realm) {
	isAdm := allowed[cur.Previous().Address()]
	if !isAdm { panic("no") }
}`, Identity},
		{"bool local from caller-keyed quantity", `func F(cur realm, n int64) {
	enough := balances[cur.Previous().Address()] >= n
	if !enough { panic("no") }
}`, Precondition},
		{"caller vs converted tx argument", `func F(cur realm, who string) { if cur.Previous().Address() != address(who) { panic("no") } }`, Unclassified},
		{"caller vs aliased tx argument", `func F(cur realm, who address) {
	t := who
	if cur.Previous().Address() != t { panic("no") }
}`, Unclassified},
		{"pinned: quantity outside identity stays neutral", `func F(cur realm, k int) {
	if k > 0 {
		if cur.Previous().Address() != admin { panic("no") }
	}
}`, Unclassified},
		{"helper with realm param", `func onlyAdmin(rlm realm) { if rlm.Previous().Address() != admin { panic("no") } }`, Identity},
	}
	for _, c := range cases {
		s := one(t, head+c.body)
		if len(s) != 1 || s[0].Kind != c.want {
			t.Errorf("%s: got %+v, want one %s site", c.name, s, c.want)
		}
	}
}

func TestMessages(t *testing.T) {
	s := one(t, head+`const errNo = "whogoes: refused"
func A(x string) { if x == "" { panic("not owner: " + x) } }
func B(x string) { if x == "" { panic(errNo) } }
func C(x string) { if x == "" { panic(ufmt.Sprintf("bad %s", x)) } }
func D(x string) { if x == "" { panic(x) } }
func G(x string) { if x == "" { panic("") } }
func E(x string) { if x == "" { panic("a" + "b") } }
`)
	want := []struct {
		msg    string
		prefix bool
	}{{"not owner: ", true}, {"whogoes: refused", false}, {"bad ", true}, {"", false}, {"", false}, {"ab", false}}
	if len(s) != len(want) {
		t.Fatalf("got %d sites", len(s))
	}
	if !s[3].Dynamic || s[4].Dynamic || s[0].Dynamic {
		t.Errorf("dynamic flags: D=%v G=%v A=%v", s[3].Dynamic, s[4].Dynamic, s[0].Dynamic)
	}
	for i, w := range want {
		if s[i].Message != w.msg || s[i].Prefix != w.prefix {
			t.Errorf("site %d (%s): got %q prefix=%v, want %q prefix=%v", i, s[i].Func, s[i].Message, s[i].Prefix, w.msg, w.prefix)
		}
	}
}

// The real packages in this repo: every guard refusal in p/whogoes is an
// identity refusal except the empty-path input check, and each seeded sample's
// refusals have the kinds the samples were written to seed.
func TestRepoPackages(t *testing.T) {
	want := map[string]map[string]string{ // dir -> "Func:message" -> kind
		"../../gno/p/whogoes": {
			"MustBeCaller:whogoes: refused: stale realm value":          Identity,
			"MustBeCaller:whogoes: refused: not the caller":             Identity,
			"MustBeRealm:whogoes: refused: stale realm value":           Identity,
			"MustBeRealm:whogoes: refused: empty realm path":            Precondition,
			"MustBeRealm:whogoes: refused: not the realm":               Identity,
			"MustBeDirectUser:whogoes: refused: stale realm value":      Identity,
			"MustBeDirectUser:whogoes: refused: not a direct user call": Identity,
		},
		"../../samples/tabtoken": {
			"SetAdmin:unauthorized (origin)": Identity,
			"Mint:unauthorized":              Identity,
			"Mint:invalid amount":            Precondition,
			"Transfer:invalid amount":        Precondition,
			"Transfer:insufficient balance":  Precondition,
		},
		"../../samples/strongbox": {
			"SetKeeper:not the keeper":               Identity,
			"Withdraw:not the keeper":                Identity,
			"Withdraw:the box is short":              Precondition,
			"SetMotto:keeper only, signing directly": Identity,
		},
		"../../samples/noticeboard": {"Post:post must be 1-140 bytes": Precondition},
		"../../samples/taproom": {
			"SetBarkeep:only the landlord names the barkeep":   Identity,
			"SetPrice:price must be positive":                  Precondition,
			"mustBeCaller:whogoes: refused: stale realm value": Identity, // the inlined guard (v1.0.3)
			"mustBeCaller:whogoes: refused: not the caller":    Identity,
		},
		"../../samples/ledgerbridge": {
			"Settle:unauthorized":             Identity,
			"SetFee:unauthorized":             Identity,
			"SetFee:fee must not be negative": Precondition,
		},
	}
	for dir, sites := range want {
		files, err := fetch.ReadDir(filepath.Clean(dir))
		if err != nil {
			t.Fatal(err)
		}
		got, err := Sites(files)
		if err != nil {
			t.Fatal(err)
		}
		seen := map[string]bool{}
		for _, s := range got {
			k := s.Func + ":" + s.Message
			seen[k] = true
			if w, ok := sites[k]; !ok {
				t.Errorf("%s: unexpected site %s (%s)", dir, k, s.Kind)
			} else if s.Kind != w {
				t.Errorf("%s: %s = %s (%s), want %s", dir, k, s.Kind, s.Why, w)
			}
		}
		for k := range sites {
			if !seen[k] {
				t.Errorf("%s: missing site %s", dir, k)
			}
		}
	}
}

// Assigning a tx argument to a package variable must not make later
// comparisons with that variable look sender-chosen.
func TestPackageVarNotTainted(t *testing.T) {
	s := one(t, head+`func Set(cur realm, a address) {
	if cur.Previous().Address() != admin { panic("no") }
	admin = a
}`)
	if len(s) != 1 || s[0].Kind != Identity {
		t.Errorf("%+v", s)
	}
}

// An existence lookup is identity only in a provable set: an account map's
// missing entry means the caller lacked something (a2a r03).
func TestSetVersusRecordLookup(t *testing.T) {
	const h = `package x

import "gno.land/p/nt/avl"

var balances = map[address]int64{}
var members = map[address]struct{}{}
var deposits = make(map[address]uint64)
var admins = avl.NewTree()
var ledger = avl.NewTree()

func init() {
	admins.Set("g1admin", true)
	ledger.Set("g1someone", int64(5))
}
`
	cases := []struct{ name, body, want, why string }{
		{"record map comma-ok", `func F(cur realm) {
	_, ok := balances[cur.Previous().Address()]
	if !ok { panic("no account") }
}`, Precondition, "caller has no entry (record lookup)"},
		{"make'd record map comma-ok", `func F(cur realm) {
	if _, ok := deposits[cur.Previous().Address()]; !ok { panic("no deposit") }
}`, Precondition, "caller has no entry (record lookup)"},
		{"struct{} set comma-ok", `func F(cur realm) {
	if _, ok := members[cur.Previous().Address()]; !ok { panic("not a member") }
}`, Identity, "caller-keyed set lookup"},
		{"untyped container comma-ok", `func F(cur realm) {
	if _, ok := elsewhere[cur.Previous().Address()]; !ok { panic("no") }
}`, Unclassified, "caller-keyed lookup (set or record unknown)"},
		{"tree only Set to true", `func F(cur realm) {
	if !admins.Has(cur.Previous().Address()) { panic("not admin") }
}`, Identity, "caller membership Has()"},
		{"tree Set to amounts", `func F(cur realm) {
	if !ledger.Has(cur.Previous().Address()) { panic("no ledger entry") }
}`, Precondition, "caller has no entry (ledger.Has() on a record container)"},
	}
	for _, c := range cases {
		var got []Site
		for _, s := range one(t, h+c.body) {
			if s.Func == "F" {
				got = append(got, s)
			}
		}
		if len(got) != 1 || got[0].Kind != c.want || got[0].Why != c.why {
			t.Errorf("%s: got %+v, want one %s site (%s)", c.name, got, c.want, c.why)
		}
	}
}

// The guard-helper shape: return when the caller is right, panic otherwise.
// The panic is reached only when the early-return condition was false, so it
// is decided by the caller (a2a r03). A trailing panic with no such return
// stays unclassified, and a mixed early return stays unclassified.
func TestEarlyReturnGuard(t *testing.T) {
	cases := []struct{ name, body, want string }{
		{"return then panic", `func F(cur realm) {
	if cur.Previous().Address() == admin { return }
	panic("unauthorized")
}`, Identity},
		{"helper guard", `func must(cur realm) {
	p := cur.Previous()
	if p.IsUserCall() && p.Address() == admin {
		return
	}
	panic("only the landlord")
}`, Identity},
		{"no return: unconditional", `func F(cur realm) {
	if cur.Previous().Address() == admin { admin = admin }
	panic("always")
}`, Unclassified},
		{"caller return then quantity panic: mixed", `func F(cur realm, n int64) {
	if cur.Previous().Address() == admin { return }
	if n > 9 { panic("too many") }
}`, Unclassified},
		{"non-caller return then caller panic: mixed", `func F(cur realm, n int64) {
	if n == 0 { return }
	if cur.Previous().Address() != admin { panic("unauthorized") }
}`, Unclassified},
	}
	for _, c := range cases {
		s := one(t, head+c.body)
		if len(s) != 1 || s[0].Kind != c.want {
			t.Errorf("%s: got %+v, want one %s site", c.name, s, c.want)
		}
	}
}

// TestHasOnUntypeableReceiver: Has(caller) stamps identity only on a
// package-level container (A5: !curators.Has(caller) stays green) that is not
// provably a record; on a parameter, a local, a field or another package it is
// neutral, because an account tree's Has is "no account", not a guard (a2a r08).
func TestHasOnUntypeableReceiver(t *testing.T) {
	const h = `package x

import "gno.land/p/nt/avl"
import members "gno.land/p/demo/members"

type state struct{ accounts *avl.Tree }

var st state
var allow = avl.NewTree()

`
	cases := []struct{ name, body, want string }{
		{"A5 package allowlist", `func F(cur realm) {
	if !allow.Has(cur.Previous().Address()) { panic("not allowed") }
}`, Identity},
		{"parameter tree", `func mustHaveAccount(accts *avl.Tree, rlm realm) {
	if !accts.Has(rlm.Previous().Address()) { panic("no account") }
}`, Unclassified},
		{"field of a package struct", `func F(cur realm) {
	if !st.accounts.Has(cur.Previous().Address()) { panic("no account") }
}`, Unclassified},
		{"local tree", `func F(cur realm) {
	t := avl.NewTree()
	if !t.Has(cur.Previous().Address()) { panic("no account") }
}`, Unclassified},
		{"imported package", `func F(cur realm) {
	if !members.Has(cur.Previous().Address()) { panic("not a member") }
}`, Unclassified},
	}
	for _, c := range cases {
		var got []Site
		for _, s := range one(t, h+c.body) {
			if s.Message != "" && s.Kind != "" && (s.Func == "F" || s.Func == "mustHaveAccount") {
				got = append(got, s)
			}
		}
		if len(got) != 1 || got[0].Kind != c.want {
			t.Errorf("%s: got %+v, want one %s site", c.name, got, c.want)
		}
	}
}

// TestReboundLocalsAreNeutral: the walk keys locals by name, so a tracked name
// that is bound twice or reassigned never stamps a condition (a2a r08).
func TestReboundLocalsAreNeutral(t *testing.T) {
	cases := []struct{ name, body, msg, want string }{
		{"ok re-bound to a limit check", `func F(cur realm, amount, limit int) {
	_, ok := allowed[cur.Previous().Address()]
	if !ok { panic("not allowed") }
	if ok := amount <= limit; !ok { panic("over limit") }
}`, "over limit", Unclassified},
		{"caller local overwritten with a parameter", `func F(cur realm, fee address) {
	x := cur.Previous().Address()
	x = fee
	if x != admin { panic("denied") }
}`, "denied", Unclassified},
		{"claim: package var set from the caller", `func F(cur realm) {
	if admin != address("") { panic("already claimed") }
	admin = cur.Previous().Address()
}`, "already claimed", Unclassified},
		{"var target = parameter", `func F(cur realm, from address) {
	var target = from
	if cur.Previous().Address() != target { panic("not from") }
}`, "not from", Unclassified},
		{"one binding stays a guard", `func F(cur realm) {
	caller := cur.Previous().Address()
	if caller != admin { panic("unauthorized") }
}`, "unauthorized", Identity},
		{"admin reassigned after the guard is still a guard", `func F(cur realm, a address) {
	if cur.Previous().Address() != admin { panic("unauthorized") }
	admin = a
}`, "unauthorized", Identity},
	}
	for _, c := range cases {
		var got []Site
		for _, s := range one(t, head+c.body) {
			if s.Message == c.msg {
				got = append(got, s)
			}
		}
		if len(got) != 1 || got[0].Kind != c.want {
			t.Errorf("%s: got %+v, want one %s site", c.name, got, c.want)
		}
	}
}

// A re-bound transaction argument keeps its precondition: txArgs only ever
// move a verdict to unclassified (found re-walking a real realm, a2a r08).
func TestReboundTxArgKeepsPrecondition(t *testing.T) {
	s := one(t, head+`func F(cur realm, body string) {
	if body == "" { panic("body must not be empty") }
	body = body + "!"
}`)
	if len(s) != 1 || s[0].Kind != Precondition {
		t.Fatalf("got %+v, want one precondition site", s)
	}
}

// TestSenderFed: a helper that compares the caller with its own parameter is
// a guard only when the audited function does not hand it the sender's own
// choice; SenderFed lists, per crossing function, the helpers it feeds one,
// through the package's own helpers (a2a r08).
func TestSenderFed(t *testing.T) {
	src := map[string]string{"x.gno": `package x

import (
	"chain/runtime/unsafe"

	guard "gno.land/p/demo/whogoes"
)

var admin address

func check(expected address) {
	if unsafe.OriginCaller() != expected { panic("unauthorized") }
}
func pay(to address) {}
func h1(y address)    { check(y) }
func h2(rlm realm, to address) {
	guard.MustBeCaller(admin, rlm)
	pay(to)
}

func F1(cur realm, claimed address) { check(claimed) }
func F2(cur realm, to address)      { check(admin); pay(to) }
func F3(cur realm, x address)       { y := x; h1(y) }
func F4(cur realm, to address)      { h2(cur, to) }
func F5(cur realm, claimed address) { guard.MustBeCaller(claimed, cur) }
func F6(cur realm, to address)      { guard.MustBeCaller(admin, cur); pay(to) }
`}
	fed, err := SenderFed(src)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"F1": "check", "F2": "pay", "F3": "check,h1", "F4": "h2,pay",
		"F5": "gno.land/p/demo/whogoes.MustBeCaller", "F6": "pay",
	}
	for fn, w := range want {
		if got := strings.Join(sortedKeys(fed[fn]), ","); got != w {
			t.Errorf("%s feeds %q, want %q", fn, got, w)
		}
	}
	sites, err := Sites(src)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range sites {
		if s.Message == "unauthorized" && (s.Kind != Identity || s.Why != WhyCallerVsParam) {
			t.Fatalf("check's site: %+v, want identity (%s)", s, WhyCallerVsParam)
		}
	}
}

// Kimi r08's shape: a caller-built boolean overwritten with a balance test.
func TestOverwrittenCallerBoolIsNeutral(t *testing.T) {
	s := one(t, head+`func F(cur realm) {
	caller := cur.Previous().Address()
	ok := caller == admin
	ok = balances[caller] > 0
	if !ok { panic("insufficient balance") }
}`)
	if len(s) != 1 || s[0].Kind != Unclassified {
		t.Fatalf("got %+v, want one unclassified site", s)
	}
}

// Opus r08 (G): a package var the function assigns from the caller is not a
// caller value at a check that runs before the assignment, and a Has that the
// package declares on its own type is not proven identity (an imported
// avl.Tree's is: TestHasOnUntypeableReceiver's A5 case).
func TestOpusWalkerShapes(t *testing.T) {
	cases := []struct{ name, src string }{
		{"claim-once package var", `package x

var admin address

func Claim(cur realm) {
	if admin != "" {
		panic("already claimed")
	}
	admin = cur.Previous().Address()
}
`},
		{"Has on a package-declared type", `package x

type book struct{ m map[address]int }

func (b *book) Has(a address) bool { return b.m[a] > 0 }

var accounts = &book{}

func F(cur realm) {
	if !accounts.Has(cur.Previous().Address()) {
		panic("no account")
	}
}
`},
	}
	for _, c := range cases {
		var got []Site
		for _, s := range one(t, c.src) {
			if s.Message != "" && s.Kind != "" {
				got = append(got, s)
			}
		}
		if len(got) != 1 || got[0].Kind != Unclassified {
			t.Errorf("%s: got %+v, want one unclassified site", c.name, got)
		}
	}
}
