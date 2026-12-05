package classify

import (
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// The registry (Gno) refuses a filing whose fix line or grey reason differs
// from its own list by one byte, so the Go side must emit exactly those
// strings. This reads gno/r/whogoes/payload.gno and checks both directions
// that matter: every Go fix line is the registry's line for its class, and
// every grey reason the Go side can emit is one the registry accepts (a2a r03).
func TestFixLinesAndGreyReasonsMatchRegistry(t *testing.T) {
	src, err := os.ReadFile("../../gno/r/whogoes/payload.gno")
	if err != nil {
		t.Fatal(err)
	}
	s := string(src)
	reg := map[string]string{}
	for _, m := range regexp.MustCompile(`(?m)^\s*("[^"]+"):\s*("(?:[^"\\]|\\.)*"),$`).FindAllStringSubmatch(s, -1) {
		k, _ := strconv.Unquote(m[1])
		v, _ := strconv.Unquote(m[2])
		reg[k] = v
	}
	for _, c := range []struct {
		red    []string
		latent bool
	}{{[]string{P3, P4}, false}, {[]string{P4}, false}, {[]string{P3}, false}, {nil, true}} {
		class, fix := ClassOf(c.red, c.latent)
		if reg[class] != fix {
			t.Errorf("class %q: Go fix %q, registry %q", class, fix, reg[class])
		}
	}
	consts := map[string]string{}
	for _, m := range regexp.MustCompile(`(?m)^\s*(fixOpen|fixBorrow)\s*=\s*("(?:[^"\\]|\\.)*")`).FindAllStringSubmatch(s, -1) {
		consts[m[1]], _ = strconv.Unquote(m[2])
	}
	goSrc, _ := os.ReadFile("classify.go")
	for name, v := range consts {
		if !strings.Contains(string(goSrc), strconv.Quote(v)) {
			t.Errorf("registry %s %q is not emitted verbatim by classify.go", name, v)
		}
	}
	if len(consts) != 2 {
		t.Fatalf("found %d of fixOpen/fixBorrow in payload.gno", len(consts))
	}
	i := strings.Index(s, "var greyReasons = []string{")
	j := strings.Index(s[i:], "}")
	accepted := map[string]bool{}
	for _, m := range regexp.MustCompile(`"([a-z-]+)"`).FindAllStringSubmatch(s[i:i+j], -1) {
		accepted[m[1]] = true
	}
	emit := regexp.MustCompile(`(?:grey|greyAudit)\("([a-z-]+)"|Reason: *"([a-z-]+)"`)
	for _, f := range []string{"classify.go", "../../cmd/wgt/audit.go"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range emit.FindAllStringSubmatch(string(b), -1) {
			r := m[1] + m[2]
			if !accepted[r] {
				t.Errorf("%s emits grey reason %q, which the registry refuses", f, r)
			}
		}
	}
}
