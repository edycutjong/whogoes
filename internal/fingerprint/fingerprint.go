// Package fingerprint reads a clone's observable state — Render("") plus every
// exported non-writing getter with zero arguments or one address (the latter at
// a fixed identity set) — normalizes per-clone names, and diffs two reads.
// Cells are classified on state, never on caller addresses.
package fingerprint

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/edycutjong/whogoes/internal/analyze"
)

// MaxBystanders caps the minted bystander identities read per address getter.
const MaxBystanders = 8

type Querier interface {
	Query(path, data string) (string, error)
}

// Spec says what to read on one clone.
type Spec struct {
	Path      string
	HasRender bool
	Getters   []analyze.Func // already screened: no r/ reach, no writes
	IDs       []string       // identity set for one-address getters
	// Norm maps per-clone literals (clone path and address, hop/lure paths and
	// addresses) to stable tokens; longest key replaced first.
	Norm map[string]string
}

type State struct {
	Render  []string          `json:"render"`
	Getters map[string]string `json:"getters"`
}

// PkgIDHex is the hex PkgID the VM prints inside object ids, ref(<hex>:<n>),
// for a realm path: sha256(path)[:20] with the first nibble cleared
// (gnovm/pkg/gnolang/realm.go derivePkgID at the Onyx commit; the flag bits it
// sets are for stdlib, p/ and test paths, never a clone or helper realm). Each
// clone is its own package, so an effect that prints a heap object differs
// between two clones by this hex alone unless it is normalised (a2a r08).
func PkgIDHex(path string) string {
	h := sha256.Sum256([]byte(path))
	h[0] &= 0x0F
	return hex.EncodeToString(h[:20])
}

func (s Spec) normalize(v string) string {
	keys := make([]string, 0, len(s.Norm))
	for k := range s.Norm {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return len(keys[i]) > len(keys[j]) })
	for _, k := range keys {
		v = strings.ReplaceAll(v, k, s.Norm[k])
	}
	return v
}

// Read queries the chain once.
func Read(q Querier, s Spec) (State, error) {
	st := State{Getters: map[string]string{}}
	if s.HasRender {
		out, err := q.Query("vm/qrender", s.Path+":")
		if err != nil {
			return st, fmt.Errorf("render: %w", err)
		}
		for _, l := range strings.Split(out, "\n") {
			if l = strings.TrimRight(l, " \t\r"); l != "" {
				st.Render = append(st.Render, s.normalize(l))
			}
		}
	}
	for _, g := range s.Getters {
		calls := []string{g.Name + "()"}
		if len(g.Params) == 1 {
			calls = calls[:0]
			for _, id := range s.IDs {
				calls = append(calls, fmt.Sprintf("%s(address(%q))", g.Name, id))
			}
		}
		for _, call := range calls {
			out, err := q.Query("vm/qeval", s.Path+"."+call)
			if err != nil {
				return st, fmt.Errorf("getter %s: %w", call, err)
			}
			st.Getters[s.normalize(call)] = s.normalize(strings.TrimSpace(out))
		}
	}
	return st, nil
}

// Volatile compares two reads taken with no tx in between. No state can change
// without a tx, so whatever differs reads the block context (height, time).
// A render line that moved only in some digit runs ("height: 5" → "height: 6")
// keeps its place in every diff with just those runs masked (MaskKey), so the
// moving number never shows up as an effect and the rest of the line still
// does; a render line that moved any other way is dropped by content; a getter
// that moved is dropped by name (GetterKey). volatile lists what was set aside
// (getter names, then "render: <shape>"). A clock costs one observable, never
// the whole audit (a2a r03; masks a2a r04).
func Volatile(a, b State) (drop map[string]bool, volatile []string) {
	drop = map[string]bool{}
	ca, cb := count(a.Render), count(b.Render)
	var onlyA, onlyB []string
	for l, n := range ca {
		if cb[l] != n {
			onlyA = append(onlyA, l)
		}
	}
	for l, n := range cb {
		if ca[l] != n {
			onlyB = append(onlyB, l)
		}
	}
	sort.Strings(onlyA)
	sort.Strings(onlyB)
	byShape := func(ls []string) map[string][]string {
		m := map[string][]string{}
		for _, l := range ls {
			m[shape(l)] = append(m[shape(l)], l)
		}
		return m
	}
	sa, sb := byShape(onlyA), byShape(onlyB)
	// Pair each moved line with the same-shape line it differs from in the
	// FEWEST digit runs (a tie pairs nothing): two rows "entry 1: 5" / "entry 2: 5"
	// whose clock moved pair with their own successors, so only the clock run is
	// masked, never the row id (a2a r04 QA).
	pairedA, pairedB := map[string]bool{}, map[string]bool{}
	maskedShape := map[string]bool{}
	var shapes []string
	for sh, as := range sa {
		bs := sb[sh]
		if len(bs) == 0 || !digitRun.MatchString(as[0]) {
			continue
		}
		for _, la := range as {
			best, bestN, tie := -1, 1<<30, false
			for j, lb := range bs {
				n := len(movedRuns(la, lb))
				if n == 0 {
					continue
				}
				if n < bestN {
					best, bestN, tie = j, n, false
				} else if n == bestN {
					tie = true
				}
			}
			if best < 0 || tie {
				continue
			}
			for _, i := range movedRuns(la, bs[best]) {
				drop[MaskKey(sh, i)] = true
			}
			pairedA[la], pairedB[bs[best]] = true, true
			if !maskedShape[sh] {
				maskedShape[sh] = true
				shapes = append(shapes, sh)
			}
		}
	}
	for _, l := range onlyA {
		if !pairedA[l] {
			drop[l] = true
		}
	}
	for _, l := range onlyB {
		if !pairedB[l] {
			drop[l] = true
		}
	}
	for k, v := range a.Getters {
		w := b.Getters[k]
		if w == v {
			continue
		}
		// a getter that moved only in digit runs ("(10 int)", "h=10 motto=x")
		// keeps the rest of its value in every diff; any other move drops it
		ra, rb := digitRun.FindAllString(v, -1), digitRun.FindAllString(w, -1)
		if shape(v) == shape(w) && len(ra) > 0 && len(ra) == len(rb) {
			for i := range ra {
				if ra[i] != rb[i] {
					drop[getterMaskKey(k, i)] = true
				}
			}
			volatile = append(volatile, k+" (digits masked)")
			continue
		}
		drop[GetterKey(k)] = true
		volatile = append(volatile, k)
	}
	sort.Strings(volatile)
	sort.Strings(shapes)
	for _, sh := range shapes {
		volatile = append(volatile, "render: "+sh)
	}
	return drop, volatile
}

// movedRuns lists the digit-run positions where two same-shape lines differ.
func movedRuns(a, b string) []int {
	ra, rb := digitRun.FindAllString(a, -1), digitRun.FindAllString(b, -1)
	if len(ra) != len(rb) {
		return nil
	}
	var out []int
	for i := range ra {
		if ra[i] != rb[i] {
			out = append(out, i)
		}
	}
	return out
}

// digitRun is one run of decimal digits: a height, a time field, a counter.
var digitRun = regexp.MustCompile(`[0-9]+`)

// shape is a render line with every digit run replaced by "#".
func shape(l string) string { return digitRun.ReplaceAllString(l, "#") }

// MaskKey is the drop-set entry masking digit run i of every render line of
// this shape (NUL-prefixed: render lines never start with NUL).
func MaskKey(shape string, i int) string { return "\x00mask " + shape + "\x00" + fmt.Sprint(i) }

// mask replaces the digit runs the drop set marks as volatile with "#".
func mask(l string, drop map[string]bool) string {
	if len(drop) == 0 || !digitRun.MatchString(l) {
		return l
	}
	sh := shape(l)
	i := -1
	return digitRun.ReplaceAllStringFunc(l, func(m string) string {
		i++
		if drop[MaskKey(sh, i)] {
			return "#"
		}
		return m
	})
}

// getterMaskKey masks digit run i of getter k's value.
func getterMaskKey(k string, i int) string { return "\x00gmask " + k + "\x00" + fmt.Sprint(i) }

// maskGetter replaces the digit runs of getter k's value that moved with no tx.
func maskGetter(k, v string, drop map[string]bool) string {
	if len(drop) == 0 || !digitRun.MatchString(v) {
		return v
	}
	i := -1
	return digitRun.ReplaceAllStringFunc(v, func(m string) string {
		i++
		if drop[getterMaskKey(k, i)] {
			return "#"
		}
		return m
	})
}

func masked(ls []string, drop map[string]bool) []string {
	out := make([]string, len(ls))
	for i, l := range ls {
		out[i] = mask(l, drop)
	}
	return out
}

// GetterKey is a getter's entry in a drop set (render lines never start with
// a NUL byte, so the two namespaces cannot collide).
func GetterKey(call string) string { return "\x00getter " + call }

func count(ls []string) map[string]int {
	m := map[string]int{}
	for _, l := range ls {
		m[l]++
	}
	return m
}

// Diff is the state change from a to b as sorted, comparable lines. A render
// line that lost or gained k copies appears k times, so two effects that differ
// only in how many copies they moved never compare equal (no false EqOwner).
func Diff(a, b State, drop map[string]bool) []string {
	var out []string
	ca, cb := count(masked(a.Render, drop)), count(masked(b.Render, drop))
	for l, n := range ca {
		for k := cb[l]; !drop[l] && k < n; k++ {
			out = append(out, "- render: "+l)
		}
	}
	for l, n := range cb {
		for k := ca[l]; !drop[l] && k < n; k++ {
			out = append(out, "+ render: "+l)
		}
	}
	keys := map[string]bool{}
	for k := range a.Getters {
		keys[k] = true
	}
	for k := range b.Getters {
		keys[k] = true
	}
	for k := range keys {
		va, vb := maskGetter(k, a.Getters[k], drop), maskGetter(k, b.Getters[k], drop)
		if !drop[GetterKey(k)] && va != vb {
			out = append(out, fmt.Sprintf("~ %s: %s -> %s", k, va, vb))
		}
	}
	sort.Strings(out)
	return out
}

func Equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// shortAddr is the abbreviated address a Render often prints (g1lgzh4y…wmrd).
var shortAddr = regexp.MustCompile(`\bg1[0-9a-z]{2,37}(?:…|\.\.\.)[0-9a-z]{2,37}\b`)

// asCaller reads every mention of address from — whole, or abbreviated as a
// prefix of it, an ellipsis and a suffix of it — as address to.
func asCaller(l, from, to string) string {
	l = strings.ReplaceAll(l, from, to)
	return shortAddr.ReplaceAllStringFunc(l, func(m string) string {
		sep := "…"
		if !strings.Contains(m, sep) {
			sep = "..."
		}
		p, sfx, _ := strings.Cut(m, sep)
		if len(p) < len(from) && len(sfx) < len(from) && strings.HasPrefix(from, p) && strings.HasSuffix(from, sfx) {
			return to[:len(p)] + sep + to[len(to)-len(sfx):]
		}
		return m
	})
}

// EqualAsCaller reports whether effect a equals b once the signer's own
// address (from) is read as the owner's (to): a caller-keyed writer that let a
// stranger do for themselves exactly what the owner's call did for the owner.
// It refuses (false) when b itself mentions from, so a real reference to the
// stranger in the owner's effect is never rewritten away. P1 only — a red
// always needs exact equality (Equal).
func EqualAsCaller(a, b []string, from, to string) bool {
	if from == "" || to == "" || from == to || len(a) != len(b) || len(a) == 0 {
		return false
	}
	for _, l := range b {
		if asCaller(l, from, to) != l {
			return false
		}
	}
	// and when the stranger's own effect already names the owner, the
	// substitution would merge two identities: refuse (a2a r04 QA)
	for _, l := range a {
		if asCaller(l, to, from) != l {
			return false
		}
	}
	out := make([]string, len(a))
	for i, l := range a {
		out[i] = asCaller(l, from, to)
	}
	sort.Strings(out)
	return Equal(out, b)
}

// SHA is the SHA-256 of the normalized state (render lines in order, then
// getters in name order).
func SHA(s State) string {
	h := sha256.New()
	for _, l := range s.Render {
		fmt.Fprintf(h, "r\x00%s\n", l)
	}
	keys := make([]string, 0, len(s.Getters))
	for k := range s.Getters {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(h, "g\x00%s\x00%s\n", k, s.Getters[k])
	}
	return hex.EncodeToString(h.Sum(nil))
}
