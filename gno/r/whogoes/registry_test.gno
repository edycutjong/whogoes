package whogoes

import (
	"encoding/base64"
	"strconv"
	"strings"
	"testing"
)

// mustPanic runs f and returns the panic text ("" when it did not panic).
func mustPanic(f func()) (msg string) {
	defer func() {
		if r := recover(); r != nil {
			switch v := r.(type) {
			case string:
				msg = v
			case error:
				msg = v.Error()
			default:
				msg = "panic"
			}
		}
	}()
	f()
	return ""
}

func TestParseRealPayloads(t *testing.T) {
	cases := []struct {
		name, payload string
		rows          int
		cells         map[string]string // "Func/persona" → state
	}{
		{"tabtoken", payload_tabtoken, 3, map[string]string{"SetAdmin/P4": "red", "SetAdmin/P1": "green", "Mint/P3": "green", "Transfer/P1": "blocked", "SetAdmin/P5": "ok"}},
		{"strongbox", payload_strongbox, 3, map[string]string{"SetKeeper/P4": "green", "Withdraw/P3": "green", "SetMotto/P1": "green"}},
		{"noticeboard", payload_noticeboard, 2, map[string]string{"Post/P1": "open", "Post/P3": "skip", "SetNotice/P3": "open-realm", "SetNotice/P5": "n/a"}},
		{"taproom", payload_taproom, 2, map[string]string{"SetBarkeep/P3": "red", "SetBarkeep/P4": "red", "SetBarkeep/P2": "latent", "SetPrice/P4": "green"}},
		{"ledgerbridge", payload_ledgerbridge, 2, map[string]string{"Settle/P5": "grey", "Settle/P4": "grey", "SetFee/P1": "green"}},
	}
	for _, tc := range cases {
		a := parse(tc.payload, "dev")
		if len(a.Rows) != tc.rows {
			t.Errorf("%s: %d rows, want %d", tc.name, len(a.Rows), tc.rows)
		}
		for k, want := range tc.cells {
			fp := strings.Split(k, "/")
			got := ""
			for _, r := range a.Rows {
				if r.Func == fp[0] {
					for i, p := range personas {
						if p == fp[1] {
							got = r.Cells[i].State
						}
					}
				}
			}
			if got != want {
				t.Errorf("%s %s = %q, want %q", tc.name, k, got, want)
			}
		}
	}
	a := parse(payload_tabtoken, "dev")
	if a.Rows[0].Cells[3].Fix != fixes["origin-trust"] || a.Rows[0].Cells[3].Class != "origin-trust" {
		t.Errorf("SetAdmin red cell class/fix not canonical")
	}
	if a.Rows[0].Sig != "SetAdmin(cur realm, a address)" {
		t.Errorf("sig %q", a.Rows[0].Sig)
	}
	if a.Rows[0].FixProof == "" || a.Rows[0].FixBaseline == "" {
		t.Errorf("fix proof hashes missing")
	}
	tr := parse(payload_taproom, "dev")
	if tr.Rows[0].Cells[2].Class != "realm-trust" {
		t.Errorf("taproom SetBarkeep class %q", tr.Rows[0].Cells[2].Class)
	}
	if tr.Rows[1].Cells[1].Refuser != "gno.land/p/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/whogoes.MustBeCaller" {
		t.Errorf("SetPrice refuser %q", tr.Rows[1].Cells[1].Refuser)
	}
}

// Free text round-trips byte-identical: the four canonical fix lines and every
// sample signature survive base64 → parse → stored value.
func TestFreeTextRoundTrip(t *testing.T) {
	texts := []string{fixes["origin-trust"], fixes["realm-trust"], fixes["run-admitted"], fixOpen, fixBorrow,
		"SetAdmin(cur realm, a address)", "Mint(cur realm, to address, n int64)", "Transfer(cur realm, to address, n int64)",
		"SetBarkeep(cur realm, a address)", "SetPrice(cur realm, p int64)", "Post(cur realm, msg string)", "SetNotice(s string)"}
	for _, s := range texts {
		enc := base64.StdEncoding.EncodeToString([]byte(s))
		if got := text(1, enc, true); got != s {
			t.Errorf("round trip changed %q → %q", s, got)
		}
	}
}

func replaceLine(p, prefix, with string) string {
	lines := strings.Split(p, "\n")
	for i, l := range lines {
		if strings.HasPrefix(l, prefix) {
			lines[i] = with
			return strings.Join(lines, "\n")
		}
	}
	panic("no line " + prefix)
}

func lineOf(p, prefix string) string {
	for _, l := range strings.Split(p, "\n") {
		if strings.HasPrefix(l, prefix) {
			return l
		}
	}
	panic("no line " + prefix)
}

func setField(line string, i int, v string) string {
	f := strings.Split(line, "|")
	f[i] = v
	return strings.Join(f, "|")
}

func TestParseRejects(t *testing.T) {
	tt := payload_tabtoken
	red := lineOf(tt, "X|P4|red")
	green := lineOf(tt, "X|P1|green")
	b64 := func(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }
	cases := []struct {
		name, payload, chain, want string
	}{
		{"header", "wgt2" + tt[4:], "dev", "header must be"},
		{"lane is not this chain", tt, "onyx-1", "lane dev is not this chain (onyx-1)"},
		{"red with one hash", replaceLine(tt, "X|P4|red", setField(setField(red, 6, strings.Split(strings.Split(red, "|")[6], ",")[0]), 7, strings.Split(strings.Split(red, "|")[7], ",")[0])), "dev", "red needs exactly 2 hashes"},
		{"red with a reworded fix", replaceLine(tt, "X|P4|red", setField(red, 9, b64("just add a check"))), "dev", "canonical fix line"},
		{"red without class", replaceLine(tt, "X|P4|red", setField(red, 8, "")), "dev", "canonical fix line"},
		{"red on the stranger", replaceLine(tt, "X|P1|green", setField(setField(red, 1, "P1"), 4, "")), "dev", "only the hop (P3) and lure (P4)"},
		{"latent not on P2", replaceLine(tt, "X|P4|red", setField(setField(red, 2, "latent"), 8, "")), "dev", "latent is MsgRun (P2)"},
		{"green without refuser", replaceLine(tt, "X|P1|green", setField(green, 4, "")), "dev", "green needs a refusal hash"},
		{"green with a stamp class", replaceLine(tt, "X|P1|green", setField(green, 8, "origin-trust")), "dev", "carry no class or fix"},
		{"unknown state", replaceLine(tt, "X|P1|green", setField(green, 2, "pwned")), "dev", "unknown state pwned"},
		{"bad hash", replaceLine(tt, "X|P1|green", setField(green, 6, "AAAA")), "dev", "tx hash must be 44-char base64"},
		{"cell lane mismatch", replaceLine(tt, "X|P1|green", setField(green, 5, "onyx-1")), "dev", "cell lane must equal the audit lane"},
		{"backtick", replaceLine(tt, "X|P1|green", setField(green, 3, b64("evil`](x)"))), "dev", "backtick or control character"},
		{"newline in text", replaceLine(tt, "X|P1|green", setField(green, 3, b64("a\n# owned"))), "dev", "backtick or control character"},
		{"path not a realm", replaceLine(tt, "X|P1|green", setField(green, 7, "https://evil.example")), "dev", "path must be a gno.land/r/ path"},
		{"missing persona", replaceLine(tt, "X|P1|green", "E|"), "dev", "missing persona P1"},
		{"X before R", strings.Replace(tt, "R|SetAdmin|", "X|P5|ok|||||||\nR|SetAdmin|", 1), "dev", "X before R"},
		{"wrong field count", replaceLine(tt, "X|P1|green", green+"|extra"), "dev", "needs exactly 10 fields"},
		{"grey unknown reason", replaceLine(tt, "X|P1|green", "X|P1|grey|"+b64("because")+"||||||"), "dev", "grey needs a known reason"},
		{"unknown record", tt + "Z|1\n", "dev", "unknown record Z"},
		{"note on a closed row", tt + "N|SetAdmin|" + b64("by design") + "\n", "dev", "notes attach to open rows only"},
		{"entry on the original", replaceLine(tt, "X|P1|green", setField(green, 7, strings.Split(lineOf(tt, "wgt1|"), "|")[1])), "dev", "an entry on the original realm"},
		{"clone path is the original", strings.Replace(tt, "\nC|", "\nC|"+strings.Split(lineOf(tt, "wgt1|"), "|")[1]+"\nC|", 1), "dev", "a clone path cannot be the original realm"},
		{"open row with a red cell", replaceLine(tt, "X|P1|green", "X|P1|open|||dev|"+strings.Split(green, "|")[6]+"|"+strings.Split(green, "|")[7]+"||"), "dev", "an open row carries no red, green, blocked or latent cell"},
	}
	for _, tc := range cases {
		got := mustPanic(func() { parse(tc.payload, tc.chain) })
		if !strings.Contains(got, tc.want) {
			t.Errorf("%s: panic %q, want it to contain %q", tc.name, got, tc.want)
		}
	}
	// a latent cell on a public chain is refused, and so is any P2 verdict there
	onyx := strings.Replace(payload_taproom, "|dev|", "|onyx-1|", -1)
	if got := mustPanic(func() { parse(onyx, "onyx-1") }); !strings.Contains(got, "latent cells are local-lane only") {
		t.Errorf("latent on onyx-1: %q", got)
	}
	onyxT := strings.Replace(payload_tabtoken, "|dev|", "|onyx-1|", -1)
	if got := mustPanic(func() { parse(onyxT, "onyx-1") }); !strings.Contains(got, "MsgRun cell is grey or skip") {
		t.Errorf("green P2 on onyx-1: %q", got)
	}
}

// Stamps: only red and green cells of a curated audit; never in the overview;
// never on a community filing.
func TestStampsOnlyCuratedRedGreen(t *testing.T) {
	a := parse(payload_tabtoken, "dev")
	a.Curated = true
	l := ledger(a, a.Rows[0]) // SetAdmin: P1 green, P3 green, P4 red, P2 green
	if strings.Count(l, `<use href="#li"`) != 1 || strings.Count(l, `<use href="#ta"`) != 3 {
		t.Errorf("curated SetAdmin ledger: %d LET IN, %d TURNED AWAY stamps", strings.Count(l, `<use href="#li"`), strings.Count(l, `<use href="#ta"`))
	}
	tr := ledger(a, a.Rows[2]) // Transfer: blocked everywhere
	if strings.Contains(tr, "<use") {
		t.Errorf("blocked row got a stamp")
	}
	if strings.Contains(overview(a), "<use") {
		t.Errorf("overview has stamps")
	}
	a.Curated = false
	if strings.Contains(ledger(a, a.Rows[0]), "<use") {
		t.Errorf("community ledger got a stamp")
	}
	nb := parse(payload_noticeboard, "dev")
	nb.Curated = true
	for _, r := range nb.Rows {
		if strings.Contains(ledger(nb, r), "<use") {
			t.Errorf("open row %s got a stamp", r.Func)
		}
	}
}

func TestVerdictLine(t *testing.T) {
	a := parse(payload_tabtoken, "dev")
	if v := verdict(a); !strings.HasPrefix(v, "Open to anyone: none. 1 function let an impostor in.") {
		t.Errorf("tabtoken verdict %q", v)
	}
	tr := parse(payload_taproom, "dev")
	if v := verdict(tr); !strings.Contains(v, "1 function let an impostor in. 1 function admitted a stranger's MsgRun script") {
		t.Errorf("taproom verdict %q", v)
	}
	nb := parse(payload_noticeboard, "dev")
	// Post is open to a stranger's direct call; SetNotice only to a realm (borrow row)
	if v := verdict(nb); !strings.HasPrefix(v, "Open to anyone: Post — intended? Open to any realm (writes state without crossing): SetNotice — intended?") {
		t.Errorf("noticeboard verdict %q", v)
	}
}

// 32 rows parse and render; a 33rd is refused.
func TestThirtyTwoRows(t *testing.T) {
	p := synthetic(32)
	a := parse(p, "dev")
	a.Curated = true
	a.Filer = admin
	if len(a.Rows) != 32 {
		t.Fatalf("rows %d", len(a.Rows))
	}
	if n := len(overview(a)); n < 1000 {
		t.Errorf("overview %d bytes", n)
	}
	if got := mustPanic(func() { parse(synthetic(33), "dev") }); !strings.Contains(got, "more than 32 rows") {
		t.Errorf("33 rows: %q", got)
	}
}

// synthetic copies the SetAdmin row n times under new names (F0, F1, …).
func synthetic(n int) string {
	lines := strings.Split(strings.TrimRight(payload_tabtoken, "\n"), "\n")
	var head, row []string
	in := false
	for _, l := range lines {
		if strings.HasPrefix(l, "R|") {
			in = strings.HasPrefix(l, "R|SetAdmin|")
			if in {
				row = append(row, l)
			}
			continue
		}
		if in {
			row = append(row, l)
		} else if !strings.HasPrefix(l, "X|") && !strings.HasPrefix(l, "E|") && !strings.HasPrefix(l, "F|") && !strings.HasPrefix(l, "B|") {
			head = append(head, l)
		}
	}
	out := strings.Join(head, "\n") + "\n"
	for i := 0; i < n; i++ {
		r := strings.Join(row, "\n")
		r = strings.Replace(r, "R|SetAdmin|", "R|F"+strconv.Itoa(i)+"|", 1)
		out += r + "\n"
	}
	return out
}

// A filed reason is data, never markdown: a community filer's blocked reason
// with a link, an image and a pipe stays inside one code span of one cell.
func TestReasonIsNotMarkdown(t *testing.T) {
	evil := "precondition: ![x](h://e) [y](h://e) | z"
	p := replaceLine(payload_tabtoken, "X|P1|blocked", setField(lineOf(payload_tabtoken, "X|P1|blocked"), 3, base64.StdEncoding.EncodeToString([]byte(evil))))
	a := parse(p, "dev")
	a.Filer = admin
	var tr *Row
	for _, r := range a.Rows {
		if r.Func == "Transfer" {
			tr = r
		}
	}
	got := cellText(a, tr.Cells[1])
	if !strings.Contains(got, "`precondition: ![x](h://e) [y](h://e) \\| z`") || strings.Count(got, "|") != 1 {
		t.Errorf("reason not contained: %q", got)
	}
	short := tableCell(tr.Cells[1])
	if short != "□ BLOCKED" { // filed free text never reaches the table
		t.Errorf("table cell not contained: %q", short)
	}
}

// Every curated red count has a row to feature: redRow reads the cells, so the
// home page never dereferences a missing row (a2a r03).
func TestRedRowMatchesRedCount(t *testing.T) {
	for _, p := range []string{payload_tabtoken, payload_taproom, payload_strongbox, payload_noticeboard, payload_ledgerbridge} {
		a := parse(p, "dev")
		red, _, _, _, _, _ := counts(a)
		if (red > 0) != (redRow(a) != nil) {
			t.Errorf("%s: red count %d but redRow %v", a.Target, red, redRow(a))
		}
	}
}

// Every state the registry renders has a row on the rules page.
func TestRulesNameEveryState(t *testing.T) {
	r := rules()
	for _, st := range []string{"red", "green", "blocked", "open", "open-realm", "latent", "grey"} {
		w := strings.Split(word(st), " (")[0] // "LATENT (local lane)" is "LATENT" on the rules page
		if !strings.Contains(r, "**"+w+"**") {
			t.Errorf("rules page has no row for %s (%q)", st, word(st))
		}
	}
}

// A demo signature is pinned to the registry's chain and to a height it has
// already reached: a local-lane hash never renders as an onyx-1 link (a2a r03).
func TestDemoLaneAndHeight(t *testing.T) {
	const tail = "|gno.land/r/a/tok|gno.land/r/b/lure|50|kmf2EYZDsPEWgcrTx+zCfLM+tt6b7WsQ/0HUusm9r+I=|g1lgzh4yj7xm32vr92ptq9uzmg9etnev3uxrwmrd|g1lgzh4yj7xm32vr92ptq9uzmg9etnev3uxrwmrd"
	if d := parseDemo("demo2|dev"+tail, "dev", 60); d.Lane != "dev" || d.Height != 50 {
		t.Errorf("valid demo parsed as %+v", d)
	}
	cases := []struct{ name, payload, chain string; height int64; want string }{
		{"local demo on onyx-1", "demo2|dev" + tail, "onyx-1", 60, "demo lane dev is not this chain (onyx-1)"},
		{"future height", "demo2|dev" + tail, "dev", 49, "no later than this block"},
		{"old format", "demo1" + tail, "dev", 60, "demo payload must be demo2"},
	}
	for _, c := range cases {
		if got := mustPanic(func() { parseDemo(c.payload, c.chain, c.height) }); !strings.Contains(got, c.want) {
			t.Errorf("%s: panic %q, want %q", c.name, got, c.want)
		}
	}
}
