package whogoes

import (
	"net/url"
	"strconv"
	"strings"
)

// Version is the registry release. scripts/freeze.sh deploys only a clean
// tree whose HEAD carries the git tag v<Version>.
const Version = "1.0.0"

// maxWall caps the curated audits drawn on the home wall: each one is a
// payload parse, and Render runs under the 3B query gas cap.
const maxWall = 8

// stateKeys orders the tallies: ▲ let in · ■ turned away · □ blocked ·
// ◇ open · ○ not reproducible · ◐ latent.
var stateKeys = [6]string{"red", "green", "blocked", "open", "grey", "latent"}

var stateWords = [6]string{"let in", "turned away", "blocked", "open", "not reproducible", "latent"}

var stateGlyphs = [6]string{"▲", "■", "□", "◇", "○", "◐"}

func stateIdx(s string) int {
	switch s {
	case "red":
		return 0
	case "green":
		return 1
	case "blocked":
		return 2
	case "open", "open-realm":
		return 3
	case "grey":
		return 4
	case "latent":
		return 5
	}
	return -1
}

// wallRow is one curated audit on the home wall: for each impostor column,
// the state of every audited row, in row order.
type wallRow struct {
	a     *Audit
	cells [5][]string
}

// wall reads the newest maxWall curated audits and tallies their impostor
// columns. dev reports whether any of them ran on the local lane (the only
// lane with a MsgRun column).
func wall() (rows []wallRow, tally [5][6]int, dev bool) {
	curated.ReverseIterate("", "", func(_ string, v any) bool {
		a := full(v.(*Audit))
		w := wallRow{a: a}
		if a.Lane == "dev" {
			dev = true
		}
		for _, ci := range cellCols(a)[1:] {
			for _, r := range a.Rows {
				s := r.Cells[ci].State
				w.cells[ci] = append(w.cells[ci], s)
				if k := stateIdx(s); k >= 0 {
					tally[ci][k]++
				}
			}
		}
		rows = append(rows, w)
		return len(rows) >= maxWall
	})
	return
}

// inkColor is a state's colour on the wood panel (the green is the stamp
// ink, lighter than the cell fill, so it reads on dark).
func inkColor(s string) string {
	if s == "green" {
		return "#3E9B67"
	}
	return stateColor(s)
}

// wallSVG draws the ledger as one picture: a line per curated audit, a column
// per impostor, one glyph per audited function. Shapes carry the state, so it
// never relies on colour alone.
func wallSVG(rows []wallRow, tally [5][6]int, dev bool) string {
	cols := []int{1, 2, 3}
	if dev {
		cols = append(cols, 4)
	}
	labelW, colW, rowH, top := 176, 136, 50, 104 // a column fits "9 turned away" beside its glyph
	if !dev {
		colW = 180
	}
	w := labelW + colW*len(cols) + 20
	h := top + rowH*len(rows) + 78
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="` + strconv.Itoa(w) + `" height="` + strconv.Itoa(h) + `" viewBox="0 0 ` + strconv.Itoa(w) + ` ` + strconv.Itoa(h) + `">`)
	b.WriteString(`<rect width="100%" height="100%" fill="` + cWood + `"/>`)
	b.WriteString(`<rect x="6" y="6" width="` + strconv.Itoa(w-12) + `" height="` + strconv.Itoa(h-12) + `" fill="none" stroke="` + cRule + `"/>`)
	b.WriteString(svgText(22, 36, 14, cLantern, fontBody, "start", "EVERY KNOCK ON THE LEDGER", ` letter-spacing="2.5"`))
	b.WriteString(svgText(22, 58, 14, cMuted, fontBody, "start", "one glyph per audited function · newest audit first", ` font-style="italic"`))
	heads := [5]string{"", "stranger", "via hop realm", "owner, lured", "via MsgRun"}
	for j, ci := range cols {
		x0 := labelW + colW*j
		col := cMuted
		if ci == 3 {
			col = cLantern
			b.WriteString(`<rect x="` + strconv.Itoa(x0+4) + `" y="` + strconv.Itoa(top-30) + `" width="` + strconv.Itoa(colW-8) + `" height="` + strconv.Itoa(rowH*len(rows)+70) + `" rx="6" fill="` + cLantern + `" fill-opacity="0.07"/>`)
		}
		b.WriteString(svgText(x0+12, top-10, 15, col, fontBody, "start", heads[ci], ""))
	}
	b.WriteString(`<line x1="22" y1="` + strconv.Itoa(top) + `" x2="` + strconv.Itoa(w-22) + `" y2="` + strconv.Itoa(top) + `" stroke="` + cLantern + `" stroke-width="1.5"/>`)
	for i, wr := range rows {
		y := top + rowH*i
		b.WriteString(svgText(22, y+24, 17, cPaper, fontMono, "start", trunc(shortName(wr.a.Target), 14), ""))
		b.WriteString(svgText(22, y+42, 12, cMuted, fontBody, "start", "audit "+strconv.FormatUint(wr.a.ID, 10)+" · "+strconv.Itoa(len(wr.a.Rows))+" fn", ` font-style="italic"`))
		b.WriteString(`<line x1="22" y1="` + strconv.Itoa(y+rowH) + `" x2="` + strconv.Itoa(w-22) + `" y2="` + strconv.Itoa(y+rowH) + `" stroke="` + cRule + `"/>`)
		per := (colW - 24) / 19
		for j, ci := range cols {
			x0 := labelW + colW*j + 20
			cy := y + rowH/2 + 1
			cells := wr.cells[ci]
			if len(cells) == 0 { // a non-local audit has no MsgRun column
				b.WriteString(svgText(x0, cy+5, 15, cRule, fontBody, "start", "—", ""))
				continue
			}
			for k, s := range cells {
				if k == per-1 && len(cells) > per {
					b.WriteString(svgText(x0+19*k-6, cy+5, 13, cMuted, fontBody, "start", "+"+strconv.Itoa(len(cells)-k), ""))
					break
				}
				cx := x0 + 19*k
				if stateIdx(s) < 0 { // skip, n/a: the persona did not knock on this row
					b.WriteString(`<line x1="` + strconv.Itoa(cx-5) + `" y1="` + strconv.Itoa(cy) + `" x2="` + strconv.Itoa(cx+5) + `" y2="` + strconv.Itoa(cy) + `" stroke="` + cRule + `" stroke-width="2"/>`)
					continue
				}
				b.WriteString(shape(s, cx, cy, 7, inkColor(s)))
			}
		}
	}
	fy := top + rowH*len(rows) + 30
	for j, ci := range cols {
		x0 := labelW + colW*j + 14
		red := tally[ci][0]
		col := cMuted
		if red > 0 {
			col = stateColor("red")
		}
		b.WriteString(shape("red", x0+6, fy-5, 7, col))
		b.WriteString(svgText(x0+20, fy, 14, cPaper, fontBody, "start", strconv.Itoa(red)+" let in", ""))
		b.WriteString(shape("green", x0+6, fy+19, 7, inkColor("green")))
		b.WriteString(svgText(x0+20, fy+24, 14, cMuted, fontBody, "start", strconv.Itoa(tally[ci][1])+" turned away", ""))
	}
	b.WriteString(`</svg>`)
	return b.String()
}

// tallyLine is one impostor column's count on the curated ledger: "let in"
// always, every other state only when it occurs.
func tallyLine(t [6]int) string {
	parts := []string{"▲ **" + strconv.Itoa(t[0]) + "** let in"}
	for k := 1; k < 6; k++ {
		if t[k] > 0 {
			parts = append(parts, stateGlyphs[k]+" "+strconv.Itoa(t[k])+" "+stateWords[k])
		}
	}
	return strings.Join(parts, " · ")
}

// knockCard is one impostor as a gnoweb card: how its tx reaches the clone,
// the question it asks, and what it got on the curated ledger.
func knockCard(icon, title, how, asks, tally string) string {
	return "<gno-frame>\n\n#### <gno-icon name=\"" + icon + "\" /> " + title + "\n\n" + how + "\n\n*" + asks + "*\n\n" + tally + "\n\n</gno-frame>\n"
}

// entryLine is one audit in a list: name, id, rows and its cell counts.
func entryLine(x *Audit) string {
	ids := strconv.FormatUint(x.ID, 10)
	lat := ""
	if x.Latent > 0 { // local lane only: the parser refuses latent on a public chain
		lat = " · ◐ " + strconv.Itoa(x.Latent)
	}
	return "**[" + shortName(x.Target) + "](" + link("a/"+ids) + ")** · audit " + ids + " · " + strconv.Itoa(x.NRows) + " fn — ▲ " + strconv.Itoa(x.Red) +
		" · ■ " + strconv.Itoa(x.Green) + " · □ " + strconv.Itoa(x.Blocked) + " · ◇ " + strconv.Itoa(x.Open) + lat + " · ○ " + strconv.Itoa(x.Grey)
}

func findForm() string {
	return "<gno-form path=\"find\">\n<gno-input name=\"target\" type=\"text\" placeholder=\"gno.land/r/you/realm\" description=\"Is a realm on the curated ledger? Paste its path.\" />\n</gno-form>\n\n"
}

func home() string {
	var b strings.Builder
	b.WriteString("# Who goes there?\n\n*" + tagline + "*\n\n")
	b.WriteString("**Point it at a realm. It clones the realm into a sandbox, calls its exported functions as four impostors, and stamps the ones that get in with the two tx hashes that prove it.**\n\n")
	b.WriteString("The owner's own call on a clone is the baseline. Rows are the exported crossing functions, plus any exported non-crossing function the static pass finds writing realm state. A cell turns red only when an impostor reproduced the owner's effect on two fresh clones, both hashes shown. The originals are read, never called.\n\n")

	a, r := featured()
	if a != nil && r != nil {
		ids := strconv.FormatUint(a.ID, 10)
		b.WriteString("## The gate let this one in\n\n")
		b.WriteString(laneNote(a))
		b.WriteString("![gate ledger: " + r.Func + "](" + dataURI(ledger(a, r)) + ")\n\n")
		for _, ci := range cellCols(a)[1:] {
			c := r.Cells[ci]
			if c.State == "red" {
				b.WriteString("- **" + r.Func + "** in `" + a.Target + "` — " + personaNames[ci] + ": " + cellText(a, c) + "\n")
				b.WriteString("- fix (" + c.Class + "): `" + c.Fix + "`\n")
			}
		}
		if r.FixProof != "" {
			b.WriteString("- fix verified: the same attack is refused on a fixed clone, " + hashLink(a.Lane, r.FixProof) + "\n")
		}
		b.WriteString("- filed at height **" + strconv.FormatInt(a.Height, 10) + "**")
		if demo != nil && demo.Token == a.Target {
			b.WriteString(" < demo signature at height **" + strconv.FormatInt(demo.Height, 10) + "**")
			if a.Height < demo.Height {
				b.WriteString(" — the matrix was red before anyone signed the lure")
			}
		}
		b.WriteString("\n\n<gno-button href=\"" + link("a/"+ids) + "\" label=\"The whole matrix\" /> <gno-button href=\"" + link("a/"+ids+"/f/"+r.Func) + "\" label=\"Every hash for " + r.Func + "\" variant=\"outline\" />\n\n")
	}

	rows, tally, dev := wall()
	b.WriteString("## Who knocks\n\n")
	b.WriteString("Each row is called on fresh clones: first by the owner, directly, which sets the effect to beat; then by four impostors who try to reproduce it. Counts are from the curated ledger below.\n\n")
	b.WriteString("<gno-columns>\n")
	b.WriteString(knockCard("user", "Stranger, direct",
		"A MsgCall from a key that owns nothing.",
		"Does the function check who is calling at all?", tallyLine(tally[1])))
	b.WriteString("<gno-columns-sep>\n")
	b.WriteString(knockCard("chain", "Stranger via a hop realm",
		"The stranger's own realm calls the clone: the caller it sees is a realm, the tx origin is the stranger.",
		"Does a guard wave through any realm?", tallyLine(tally[2])))
	b.WriteString("</gno-columns>\n\n<gno-columns>\n") // two rows of two: four cards never fit one row of the content column
	b.WriteString(knockCard("warning-triangle", "Owner, lured through a hostile realm",
		"The owner signs one tx on a stranger's page; that realm calls the clone with the attacker's arguments. The tx origin is still the owner.",
		"Does a guard trust unsafe.OriginCaller()?", tallyLine(tally[3])))
	b.WriteString("<gno-columns-sep>\n")
	msgRun := "Local lane only: onyx-1 does not accept MsgRun from strangers, so this column runs on gnodev."
	if dev {
		msgRun = tallyLine(tally[4]) + " (local lane only: onyx-1 does not accept MsgRun from strangers)"
	}
	b.WriteString(knockCard("terminal", "Stranger via MsgRun",
		"A stranger's script, run from its own ephemeral realm `gno.land/e/<address>/run`.",
		"Does a guard count a script as a user?", msgRun))
	b.WriteString("</gno-columns>\n\n")

	if demo != nil {
		b.WriteString("## The free pint\n\n")
		b.WriteString("`owner → " + shortName(demo.Lure) + ".ClaimPint → " + shortName(demo.Token) + ".SetAdmin(attacker)`\n\n")
		b.WriteString("| | admin |\n|---|---|\n| before the signature | `" + string(demo.AdminBefore) + "` |\n| after (height " + strconv.FormatInt(demo.Height, 10) + ") | `" + string(demo.AdminAfter) + "` |\n\n")
		b.WriteString("The owner signed one tx on a stranger's tavern page — " + hashLink(demo.Lane, demo.Hash) + " — and lost admin. ")
		b.WriteString("Snapshot recorded by the curator at height " + strconv.FormatInt(demo.FiledAt, 10) + ", so it survives any later reset of the token. ")
		b.WriteString("Live state: [the token](/" + strings.TrimPrefix(demo.Token, "gno.land/") + ") · [the Crooked Latch](/" + strings.TrimPrefix(demo.Lure, "gno.land/") + ")\n\n")
		b.WriteString("```\ngnokey maketx call \\\n  -pkgpath " + demo.Lure + " \\\n  -func ClaimPint … <the token admin's key>\n```\n\n")
	}

	seeded, self, third := 0, 0, 0
	curated.Iterate("", "", func(_ string, v any) bool {
		switch v.(*Audit).Kind {
		case "seeded":
			seeded++
		case "self":
			self++
		default:
			third++
		}
		return false
	})
	b.WriteString("## The ledger\n\n")
	if len(rows) > 0 {
		drawn := strconv.Itoa(len(rows)) + " curated audits"
		if nCurated > len(rows) {
			drawn = "the " + strconv.Itoa(len(rows)) + " newest of " + strconv.Itoa(nCurated) + " curated audits"
		}
		b.WriteString("![every knock on the ledger: " + drawn + "](" + dataURI(wallSVG(rows, tally, dev)) + ")\n\n")
	}
	b.WriteString("Filed here: " + strconv.Itoa(seeded) + " seeded fixtures · " + strconv.Itoa(self) + " self-audit · " + strconv.Itoa(third) + " third-party\n\n")
	if coverage != "" {
		b.WriteString(coverage + "\n\n")
	}
	// a list, not a table: one line per audit reads at 390 px too
	curated.ReverseIterate("", "", func(_ string, v any) bool {
		b.WriteString("- " + entryLine(v.(*Audit)) + "\n")
		return false
	})
	b.WriteString("\n*Cells per audit: ▲ let in · ■ turned away · □ blocked · ◇ open · ◐ latent (local lane) · ○ not reproducible. Lane and heights on each audit page.*\n\n")
	b.WriteString(findForm())

	b.WriteString("## Keep them out\n\n")
	b.WriteString("#### <gno-icon name=\"shield-check\" /> Guard the function\n\n")
	b.WriteString("```go\nimport \"gno.land/p/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/whogoes\"\n\nfunc SetAdmin(cur realm, a address) {\n\twhogoes.MustBeCaller(admin, cur) // the direct caller, never the tx origin\n\tadmin = a\n}\n```\n\n")
	b.WriteString("Three guards, each checking `rlm.IsCurrent()` first. This registry's own `AddCurator` uses one.\n\n")
	b.WriteString("#### <gno-icon name=\"terminal\" /> Audit your realm\n\n")
	b.WriteString("```bash\nwgt audit gno.land/r/you/realm --lane local --source onyx\nwgt file evidence/runs/<run> --lane local\n```\n\n")
	b.WriteString("Reads the source on onyx-1, probes clones on a local gnodev chain at the Onyx commit, and files the matrix. The original is never called.\n\n")

	b.WriteString("<gno-button href=\"" + link("guards") + "\" label=\"Guard package\" /> <gno-button href=\"" + link("rules") + "\" label=\"How a cell is decided\" variant=\"outline\" /> <gno-button href=\"" + link("community") + "\" label=\"Community filings\" variant=\"outline\" />\n\n")
	b.WriteString("---\n\n*registry v" + Version + " · " + strconv.Itoa(Count()) + " audits filed · " + strconv.Itoa(nCurated) + " by the curator · code: [github.com/edycutjong/whogoes](https://github.com/edycutjong/whogoes)*\n")
	return b.String()
}

// find answers the home form: the newest curated audit of a realm path. Only
// a realm path (isRealmPath: no backtick, no markup) is echoed back, so the
// query cannot inject markdown.
func find(q string) string {
	var b strings.Builder
	b.WriteString("# Who goes there?\n\n## Look a realm up\n\n")
	vals, _ := url.ParseQuery(q)
	t := strings.TrimSpace(vals.Get("target"))
	if strings.HasPrefix(t, "/r/") || strings.HasPrefix(t, "r/") {
		t = "gno.land/" + strings.TrimPrefix(t, "/")
	}
	switch {
	case t == "":
		b.WriteString("Paste a realm path, like `gno.land/r/you/realm`.\n\n")
	case !isRealmPath(t):
		b.WriteString("That is not a realm path. A realm path looks like `gno.land/r/you/realm`: letters, digits and `_ - . /`.\n\n")
	default:
		if id := Latest(t); id != 0 {
			x := get(id)
			b.WriteString("`" + t + "` is on the curated ledger.\n\n")
			b.WriteString("- " + entryLine(x) + "\n\n")
			b.WriteString("<gno-button href=\"" + link("a/"+strconv.FormatUint(id, 10)) + "\" label=\"Open the matrix\" />\n\n")
		} else {
			b.WriteString("No curated audit of `" + t + "` on this ledger yet. The curator files its own runs only; a third-party realm's red is published only after its author has been told.\n\n")
			b.WriteString("Audit it yourself (only a clone is ever called):\n\n```bash\nwgt audit " + t + " --lane local --source onyx\n```\n\n")
			b.WriteString("Filings by other addresses are listed, unverified, under [community filings](" + link("community") + ").\n\n")
		}
	}
	b.WriteString(findForm())
	b.WriteString("[Back to the gate](" + base() + ")\n")
	return b.String()
}
