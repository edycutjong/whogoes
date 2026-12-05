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
// without a tx, so whatever differs reads the block context (height, time):
// differing render lines and getters are both returned for dropping (getters
// under the key GetterKey(name)), and volatile lists the getters so the run
// can say which reads were set aside. A clock getter therefore costs one
// observable, never the whole audit.
func Volatile(a, b State) (drop map[string]bool, volatile []string) {
	drop = map[string]bool{}
	ca, cb := count(a.Render), count(b.Render)
	for l, n := range ca {
		if cb[l] != n {
			drop[l] = true
		}
	}
	for l, n := range cb {
		if ca[l] != n {
			drop[l] = true
		}
	}
	for k, v := range a.Getters {
		if b.Getters[k] != v {
			drop[GetterKey(k)] = true
			volatile = append(volatile, k)
		}
	}
	sort.Strings(volatile)
	return drop, volatile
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
	ca, cb := count(a.Render), count(b.Render)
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
		if !drop[GetterKey(k)] && a.Getters[k] != b.Getters[k] {
			out = append(out, fmt.Sprintf("~ %s: %s -> %s", k, a.Getters[k], b.Getters[k]))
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
var shortAddr = regexp.MustCompile(`g1[0-9a-z]{2,37}(?:…|\.\.\.)[0-9a-z]{2,37}`)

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
