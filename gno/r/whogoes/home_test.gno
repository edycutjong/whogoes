package whogoes

import (
	"net/url"
	"strconv"
	"strings"
	"testing"

	"gno.land/p/nt/avl/v0"
)

// seedLedger stores payloads the way FileAudit does for a curator (without a
// realm or chain), so the home page and the lookup read real filings.
func seedLedger(ps ...string) {
	audits, curated, latest = avl.NewTree(), avl.NewTree(), avl.NewTree()
	lastID, nCurated, demo, coverage = 0, 0, nil, ""
	for _, p := range ps {
		a := parse(p, "dev")
		a.Payload = p
		a.NRows = len(a.Rows)
		a.Red, a.Green, a.Blocked, a.Open, a.Grey, a.Latent = counts(a)
		a.Rows, a.Clones, a.Rewrites = nil, nil, nil
		lastID++
		a.ID, a.Filer, a.Curated, a.Height = lastID, admin, true, int64(100+lastID)
		audits.Set(idKey(a.ID), a)
		curated.Set(idKey(a.ID), a)
		latest.Set(a.Target, a.ID)
		nCurated++
	}
}

var allSamples = []string{payload_tabtoken, payload_strongbox, payload_noticeboard, payload_taproom, payload_ledgerbridge}

// The wall's tallies are the filed cells: per impostor column they add up to
// the audits' own red / green counts, and every red cell is drawn red.
func TestWallTallies(t *testing.T) {
	seedLedger(allSamples...)
	rows, tally, dev := wall()
	if len(rows) != 5 || !dev {
		t.Fatalf("wall: %d rows, dev %v", len(rows), dev)
	}
	red, green, colsWithRed := 0, 0, 0
	for _, ci := range []int{1, 2, 3, 4} {
		red += tally[ci][0]
		green += tally[ci][1]
		if tally[ci][0] > 0 {
			colsWithRed++
		}
	}
	wantRed, wantGreen := 0, 0
	curated.Iterate("", "", func(_ string, v any) bool {
		wantRed += v.(*Audit).Red
		wantGreen += v.(*Audit).Green
		return false
	})
	if red != wantRed || green != wantGreen {
		t.Errorf("wall tally red %d green %d, audits say red %d green %d", red, green, wantRed, wantGreen)
	}
	if tally[3][0] == 0 {
		t.Errorf("the lured column has no red (tabtoken.SetAdmin is red there)")
	}
	svg := wallSVG(rows, tally, dev)
	if got := strings.Count(svg, `fill="#D9472F"/>`); got != wantRed+colsWithRed {
		t.Errorf("wall draws %d red shapes, want %d cells + %d column totals", got, wantRed, colsWithRed)
	}
	if !strings.Contains(svg, "via MsgRun") {
		t.Errorf("local-lane wall has no MsgRun column")
	}
}

// The home page draws at most maxWall audits and says so.
func TestWallCap(t *testing.T) {
	var ps []string
	for i := 0; i < maxWall+2; i++ {
		ps = append(ps, allSamples[i%len(allSamples)])
	}
	seedLedger(ps...)
	rows, _, _ := wall()
	if len(rows) != maxWall {
		t.Errorf("wall drew %d audits, cap %d", len(rows), maxWall)
	}
	want := "the " + strconv.Itoa(maxWall) + " newest of " + strconv.Itoa(maxWall+2) + " curated audits"
	if !strings.Contains(home(), want) {
		t.Errorf("home does not say %q", want)
	}
}

func TestHomeSections(t *testing.T) {
	seedLedger(allSamples...)
	coverage, covHead = "Of 60 sampled live onyx-1 user realms: 17 cloneable", "Of 60 sampled live onyx-1 user realms, 17 could be cloned"
	h := Render("")
	coverage, covHead = "", ""
	for _, s := range []string{
		"## The gate let this one in", "## Who knocks", "## The ledger", "## Keep them out",
		"<gno-columns>", "<gno-columns-sep>", "<gno-details", "</gno-details>",
		`<gno-button href="` + link("a/"), `<gno-button href="` + link("find") + `"`, "registry v" + Version,
		"◇ **1** open",    // stranger, direct: never red, so its card leads with open
		"▲ **1** let in",  // via hop realm: taproom
		"▲ **2** let in",  // owner, lured: tabtoken.SetAdmin + taproom
		"◐ **1** latent",  // MsgRun: never red, leads with latent
		"5 of them our own seeded samples",
		"**Real realms.** Of 60 sampled", // the live-realm result is visible, not only in the details
		"Filed: 5 seeded samples.",        // zero buckets are left out
		" · audit 1 · seeded sample · ",   // every ledger row says what was audited
		"- provenance: run `",             // the red card names its run, commit and code hash
		"the audit's knocks went to ",
		"sends its transactions only to clones under our own keys; the free pint is our own demo",
	} {
		if !strings.Contains(h, s) {
			t.Errorf("home has no %q", s)
		}
	}
	if strings.Contains(h, "<gno-form") {
		t.Errorf("the lookup form belongs on :find, not on the home page")
	}
	if strings.Contains(h, "◇ **0** let in") || strings.Contains(h, "▲ **0** let in · ■ 9") {
		t.Errorf("a never-red column leads with a let-in count")
	}
	if n := strings.Count(h, "<gno-frame>"); n != 4 || n != strings.Count(h, "</gno-frame>") {
		t.Errorf("home has %d impostor cards (want 4, closed)", n)
	}
	grids := 2 // two rows of two cards, plus the fix flip's pair when the featured row has one
	if strings.Contains(h, "#### One edit turns this attack away") {
		grids = 3
	}
	if o, c := strings.Count(h, "<gno-columns>"), strings.Count(h, "</gno-columns>"); o != grids || c != grids {
		t.Errorf("home has %d/%d column grids (want %d)", o, c, grids)
	}
	if strings.Contains(h, `label="Community filings"`) {
		t.Errorf("community button shown with no non-curator filing")
	}
	if strings.Contains(h, "never called") {
		t.Errorf("home says originals are never called, but the free pint signs against our own sample original")
	}
	if strings.Contains(h, "0 self-audit") || strings.Contains(h, "Filed here") {
		t.Errorf("home still prints zero filing buckets")
	}
	// the featured red row still leads the page (A13)
	if strings.Index(h, "## The gate let this one in") > strings.Index(h, "## Who knocks") {
		t.Errorf("featured red row is not first")
	}
}

func TestFindLookup(t *testing.T) {
	seedLedger(allSamples...)
	tab := "gno.land/r/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/wgt/tabtoken"
	on := Render("find?target=" + url.QueryEscape(tab))
	if !strings.Contains(on, "is on the curated ledger") || !strings.Contains(on, link("a/1")) {
		t.Errorf("filed realm not found:\n%s", on)
	}
	short := Render("find?target=" + url.QueryEscape("/r/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/wgt/tabtoken"))
	if !strings.Contains(short, "is on the curated ledger") {
		t.Errorf("/r/ shorthand not normalised")
	}
	off := Render("find?target=" + url.QueryEscape("gno.land/r/alice/token"))
	if !strings.Contains(off, "No curated audit of `gno.land/r/alice/token`") || !strings.Contains(off, "wgt audit gno.land/r/alice/token \\\n  --lane local --source onyx \\\n  --out ~/wgt-runs/token") {
		t.Errorf("unfiled realm:\n%s", off)
	}
	for _, bad := range []string{
		"gno.land/r/x/`](javascript:alert(1))",
		"gno.land/r/x <script>",
		"https://evil.example/r/x",
		"gno.land/p/x/y",
	} {
		out := Render("find?target=" + url.QueryEscape(bad))
		if !strings.Contains(out, "That is not a realm path") || strings.Contains(out, "javascript") || strings.Contains(out, "<script") || strings.Contains(out, "evil.example") {
			t.Errorf("%q echoed or accepted:\n%s", bad, out)
		}
	}
	if !strings.Contains(Render("find"), "Paste a realm path") {
		t.Errorf("empty lookup")
	}
}

// Gas probes: the difference between these two GAS lines is what home()
// costs with a full wall (maxWall curated audits), the worst case under the
// 3B query cap. scripts/test-all.sh records both.
func eightSamples() []string {
	var ps []string
	for i := 0; i < maxWall; i++ {
		ps = append(ps, allSamples[i%len(allSamples)])
	}
	return ps
}

func TestGasProbeSeedOnly(t *testing.T) { seedLedger(eightSamples()...) }

func TestGasProbeSeedAndHome(t *testing.T) {
	seedLedger(eightSamples()...)
	_ = home()
}

// The fix flip shows the featured red cell as deployed (LET IN) and on the
// fixed clone (TURNED AWAY), with the class's edit; never for a
// community filing or a row without a verified fix.
func TestFixFlip(t *testing.T) {
	a := parse(payload_tabtoken, "dev")
	a.Curated = true
	r := a.Rows[0] // SetAdmin: P4 red, origin-trust
	if r.FixProof == "" {
		t.Fatalf("tabtoken SetAdmin has no fix proof in the test payload")
	}
	before, after := fixFlip(a, r)
	if strings.Count(before, `<use href="#li"`) != 1 || strings.Count(after, `<use href="#ta"`) != 1 ||
		strings.Contains(before, `<use href="#ta"`) || strings.Contains(after, `<use href="#li"`) {
		t.Errorf("fix flip: LET IN belongs on the as-deployed panel, TURNED AWAY on the fixed one")
	}
	for _, w := range []string{"AS DEPLOYED · SetAdmin", "unsafe.OriginCaller()", "owner, lured through a hostile realm", "two fresh clones"} {
		if !strings.Contains(before, w) {
			t.Errorf("as-deployed panel has no %q", w)
		}
	}
	for _, w := range []string{"FIXED CLONE · SAME ATTACK", "cur.Previous().Address()", "refused · " + trunc(r.FixProof, 11)} {
		if !strings.Contains(after, w) {
			t.Errorf("fixed-clone panel has no %q", w)
		}
	}
	if (r.FixBaseline != "") != strings.Contains(after, "owner's own call still works") {
		t.Errorf("fixed-clone panel claims the owner's call without a B| hash, or omits it with one")
	}
	if strings.Contains(before+after, "ONE LINE") || strings.Contains(before+after, "one line") {
		t.Errorf("the fix check may change more than one line (every site, plus an unused import)")
	}
	a.Curated = false
	if x, _ := fixFlip(a, r); x != "" {
		t.Errorf("community filing got a fix flip")
	}
	a.Curated = true
	if x, _ := fixFlip(a, a.Rows[2]); x != "" { // Transfer: no red, no fix
		t.Errorf("row without a verified fix got a fix flip")
	}
	tp := parse(payload_taproom, "dev")
	tp.Curated = true
	for _, row := range tp.Rows {
		if x, _ := fixFlip(tp, row); x != "" && row.Cells[2].State == "red" && row.Cells[3].State == "red" {
			t.Errorf("%s: red in two columns, but the single F| hash got a flip", row.Func)
		}
	}
}

// A third-party realm named on the ledger says why it is named while the
// scan's names are withheld.
func TestNamedLine(t *testing.T) {
	if namedLine(0, 0) != "" {
		t.Errorf("no third-party filing, no line")
	}
	if l := namedLine(1, 1); !strings.Contains(l, "The one third-party realm named on the ledger") || !strings.Contains(l, "no let-in, open or latent cell") {
		t.Errorf("one clean: %q", l)
	}
	if l := namedLine(2, 2); !strings.Contains(l, "The 2 third-party realms") {
		t.Errorf("two clean: %q", l)
	}
	if l := namedLine(2, 1); !strings.Contains(l, "filed after their authors were told") {
		t.Errorf("one not clean: %q", l)
	}
	for k, w := range map[string]string{"seeded": "seeded sample", "self": "self-audit", "third-party": "third-party realm"} {
		if kindWord(k) != w {
			t.Errorf("kindWord(%q) = %q", k, kindWord(k))
		}
	}
}
