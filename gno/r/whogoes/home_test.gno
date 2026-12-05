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
	coverage = "Of 60 sampled live onyx-1 user realms: 17 cloneable"
	h := Render("")
	coverage = ""
	for _, s := range []string{
		"## The gate let this one in", "## Who knocks", "## The ledger", "## Keep them out",
		"<gno-columns>", "<gno-columns-sep>", "<gno-details", "</gno-details>",
		`<gno-button href="` + link("a/"), `<gno-button href="` + link("find") + `"`, "registry v" + Version,
		"◇ **1** open",    // stranger, direct: never red, so its card leads with open
		"▲ **1** let in",  // via hop realm: taproom
		"▲ **2** let in",  // owner, lured: tabtoken.SetAdmin + taproom
		"◐ **1** latent",  // MsgRun: never red, leads with latent
		"5 of them our own seeded samples",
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
	if o, c := strings.Count(h, "<gno-columns>"), strings.Count(h, "</gno-columns>"); o != 2 || c != 2 {
		t.Errorf("home has %d/%d column grids (want two rows of two cards)", o, c)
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
	if !strings.Contains(off, "No curated audit of `gno.land/r/alice/token`") || !strings.Contains(off, "wgt audit gno.land/r/alice/token --lane local --source onyx --out ~/wgt-runs/token") {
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
// fixed clone (TURNED AWAY), with the class's one-line edit; never for a
// community filing or a row without a verified fix.
func TestFixFlip(t *testing.T) {
	a := parse(payload_tabtoken, "dev")
	a.Curated = true
	r := a.Rows[0] // SetAdmin: P4 red, origin-trust
	if r.FixProof == "" {
		t.Fatalf("tabtoken SetAdmin has no fix proof in the test payload")
	}
	f := fixFlip(a, r)
	if strings.Count(f, `<use href="#li"`) != 1 || strings.Count(f, `<use href="#ta"`) != 1 {
		t.Errorf("fix flip stamps: %d LET IN, %d TURNED AWAY", strings.Count(f, `<use href="#li"`), strings.Count(f, `<use href="#ta"`))
	}
	for _, w := range []string{"unsafe.OriginCaller()", "cur.Previous().Address()", "owner, lured through a hostile realm", "fixed clone, same attack", "two fresh clones"} {
		if !strings.Contains(f, w) {
			t.Errorf("fix flip has no %q", w)
		}
	}
	a.Curated = false
	if fixFlip(a, r) != "" {
		t.Errorf("community filing got a fix flip")
	}
	a.Curated = true
	if fixFlip(a, a.Rows[2]) != "" { // Transfer: no red, no fix
		t.Errorf("row without a verified fix got a fix flip")
	}
}
