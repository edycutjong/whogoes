package whogoes

import (
	"encoding/base64"
	"strconv"
	"strings"
)

// Night-watch palette (the design tokens). Every state also has a word and
// a distinct shape, never colour alone.
const (
	cInk     = "#15120F"
	cWood    = "#231D17"
	cRule    = "#3A3128"
	cPaper   = "#EDE3CF"
	cMuted   = "#A79C88"
	cLantern = "#E9A93B"
	fontBody = "Literata, Georgia, 'Times New Roman', serif"
	fontMono = "'Spline Sans Mono', ui-monospace, Menlo, Consolas, monospace"
)

func stateColor(s string) string {
	switch s {
	case "red":
		return "#D9472F"
	case "green":
		return "#1F5E3B"
	case "blocked":
		return "#8A7A5C"
	case "open", "open-realm":
		return "#4C6C8C"
	case "latent":
		return "#7D62A3"
	case "grey":
		return "#6F6A62"
	}
	return cRule
}

// shape draws the state's glyph centred on (cx, cy), radius r, as SVG paths
// (no font needed): ▲ red · ■ green · □ blocked · ◇ open · ◐ latent · ○ grey.
func shape(s string, cx, cy, r int, fill string) string {
	x, y, rr := strconv.Itoa(cx), strconv.Itoa(cy), strconv.Itoa(r)
	switch s {
	case "red":
		return `<path d="M` + x + ` ` + strconv.Itoa(cy-r) + `L` + strconv.Itoa(cx+r) + ` ` + strconv.Itoa(cy+r*3/4) + `H` + strconv.Itoa(cx-r) + `Z" fill="` + fill + `"/>`
	case "green":
		return `<rect x="` + strconv.Itoa(cx-r*4/5) + `" y="` + strconv.Itoa(cy-r*4/5) + `" width="` + strconv.Itoa(r*8/5) + `" height="` + strconv.Itoa(r*8/5) + `" fill="` + fill + `"/>`
	case "blocked":
		return `<rect x="` + strconv.Itoa(cx-r*4/5) + `" y="` + strconv.Itoa(cy-r*4/5) + `" width="` + strconv.Itoa(r*8/5) + `" height="` + strconv.Itoa(r*8/5) + `" fill="none" stroke="` + fill + `" stroke-width="2.5"/>`
	case "open", "open-realm":
		return `<path d="M` + x + ` ` + strconv.Itoa(cy-r) + `L` + strconv.Itoa(cx+r) + ` ` + y + `L` + x + ` ` + strconv.Itoa(cy+r) + `L` + strconv.Itoa(cx-r) + ` ` + y + `Z" fill="none" stroke="` + fill + `" stroke-width="2.5"/>`
	case "latent":
		return `<circle cx="` + x + `" cy="` + y + `" r="` + rr + `" fill="none" stroke="` + fill + `" stroke-width="2.5"/><path d="M` + x + ` ` + strconv.Itoa(cy-r) + `A` + rr + ` ` + rr + ` 0 0 0 ` + x + ` ` + strconv.Itoa(cy+r) + `Z" fill="` + fill + `"/>`
	case "grey":
		return `<circle cx="` + x + `" cy="` + y + `" r="` + rr + `" fill="none" stroke="` + fill + `" stroke-width="2.5"/>`
	}
	return ""
}

func dataURI(svg string) string {
	return "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(svg))
}

func esc(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	return strings.ReplaceAll(s, "\"", "&quot;")
}

func svgText(x, y int, size int, fill, family, anchor, s string, extra string) string {
	return `<text x="` + strconv.Itoa(x) + `" y="` + strconv.Itoa(y) + `" font-size="` + strconv.Itoa(size) + `" fill="` + fill +
		`" font-family="` + family + `" text-anchor="` + anchor + `"` + extra + `>` + esc(s) + `</text>`
}

// overview is the function × persona grid, shapes only (one glyph per cell).
func overview(a *Audit) string {
	cols := cellCols(a)
	labelW, colW, rowH, top := 230, 118, 38, 70
	w := labelW + colW*len(cols) + 20
	h := top + rowH*len(a.Rows) + 18
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="` + strconv.Itoa(w) + `" height="` + strconv.Itoa(h) + `" viewBox="0 0 ` + strconv.Itoa(w) + ` ` + strconv.Itoa(h) + `">`)
	b.WriteString(`<rect width="100%" height="100%" fill="` + cWood + `"/>`)
	heads := [5][2]string{{"owner", "direct"}, {"stranger", "direct"}, {"stranger", "via hop realm"}, {"owner, lured", "hostile realm"}, {"stranger", "via MsgRun"}}
	for j, ci := range cols {
		x := labelW + colW*j + colW/2
		col := cMuted
		if ci == 3 {
			col = cLantern
		}
		b.WriteString(svgText(x, 30, 13, col, fontBody, "middle", heads[ci][0], ""))
		b.WriteString(svgText(x, 48, 12, cMuted, fontBody, "middle", heads[ci][1], ` font-style="italic"`))
	}
	b.WriteString(`<line x1="16" y1="` + strconv.Itoa(top-8) + `" x2="` + strconv.Itoa(w-16) + `" y2="` + strconv.Itoa(top-8) + `" stroke="` + cLantern + `" stroke-width="1.5"/>`)
	for i, r := range a.Rows {
		y := top + rowH*i
		b.WriteString(`<line x1="16" y1="` + strconv.Itoa(y+rowH-4) + `" x2="` + strconv.Itoa(w-16) + `" y2="` + strconv.Itoa(y+rowH-4) + `" stroke="` + cRule + `"/>`)
		b.WriteString(svgText(20, y+rowH/2+5, 15, cPaper, fontMono, "start", trunc(r.Func, 22), ""))
		for j, ci := range cols {
			c := r.Cells[ci]
			cx, cy := labelW+colW*j+colW/2, y+rowH/2-2
			fill := stateColor(c.State)
			if !a.Curated {
				fill = cMuted
			}
			switch c.State {
			case "ok":
				b.WriteString(svgText(cx, cy+5, 13, cMuted, fontBody, "middle", "baseline", ` font-style="italic"`))
			case "skip", "":
				b.WriteString(svgText(cx, cy+5, 14, cRule, fontBody, "middle", "—", ""))
			case "n/a":
				b.WriteString(svgText(cx, cy+5, 12, cMuted, fontBody, "middle", "n/a", ""))
			default:
				b.WriteString(shape(c.State, cx, cy, 10, fill))
			}
		}
	}
	b.WriteString(`</svg>`)
	return b.String()
}

// ledger is the gate-ledger card for one row: one line per persona that
// knocked, the verdict stamped (red and green, curated only) or written flat,
// the entry (tx hash) inked beneath.
func ledger(a *Audit, r *Row) string {
	cols := cellCols(a)
	w, lineH, top := 760, 74, 92
	h := top + lineH*(len(cols)-1) + 24
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="` + strconv.Itoa(w) + `" height="` + strconv.Itoa(h) + `" viewBox="0 0 ` + strconv.Itoa(w) + ` ` + strconv.Itoa(h) + `">`)
	b.WriteString(`<defs><path id="li" d="` + stampLetIn + `"/><path id="ta" d="` + stampTurnedAway + `"/></defs>`)
	b.WriteString(`<rect width="100%" height="100%" fill="` + cWood + `"/>`)
	b.WriteString(`<rect x="8" y="8" width="` + strconv.Itoa(w-16) + `" height="` + strconv.Itoa(h-16) + `" fill="none" stroke="` + cRule + `" stroke-width="2"/>`)
	b.WriteString(svgText(28, 40, 13, cLantern, fontBody, "start", "THE GATE LEDGER · "+laneWord(a.Lane), ` letter-spacing="2"`))
	b.WriteString(svgText(28, 68, 18, cPaper, fontMono, "start", trunc(r.Sig, 64), ""))
	names := [5]string{"owner, direct", "stranger, direct", "stranger via hop realm", "owner, lured through a hostile realm", "stranger via MsgRun"}
	for k, ci := range cols {
		if ci == 0 {
			continue // the owner baseline is the reference, not a knock
		}
		c := r.Cells[ci]
		y := top + lineH*(k-1)
		b.WriteString(`<line x1="24" y1="` + strconv.Itoa(y) + `" x2="` + strconv.Itoa(w-24) + `" y2="` + strconv.Itoa(y) + `" stroke="` + cRule + `"/>`)
		lc := cPaper
		if ci == 3 {
			lc = cLantern
		}
		b.WriteString(svgText(28, y+30, 16, lc, fontBody, "start", names[ci], ""))
		b.WriteString(svgText(28, y+54, 12, cMuted, fontMono, "start", entries(c), ""))
		right := w - 36 // verdicts are right-aligned in the ledger's last column
		if a.Curated && (c.State == "red" || c.State == "green") {
			b.WriteString(stamp(c.State, right, y+12))
		} else {
			fill := stateColor(c.State)
			if !a.Curated {
				fill = cMuted
			}
			wd := word(c.State)
			b.WriteString(svgText(right, y+38, 15, cMuted, fontBody, "end", wd, ` letter-spacing="1"`))
			if g := shape(c.State, right-len(wd)*10-22, y+32, 9, fill); g != "" {
				b.WriteString(g)
			}
		}
	}
	b.WriteString(`</svg>`)
	return b.String()
}

// stamp draws a rotated verdict stamp (double border + IM Fell outline) whose
// right edge sits at x.
func stamp(state string, x, y int) string {
	id, wU, col, num := "ta", stampTurnedAwayW, "#3E9B67", 26 // the green ink is lighter than the cell fill so it reads on wood
	if state == "red" {
		id, wU, col, num = "li", stampLetInW, stateColor("red"), 30
	}
	// 128 units/em: scale 0.30 ≈ 38 px em (LET IN), 0.26 for the longer TURNED AWAY
	tw := wU * num / 100
	bw, bh := tw+28, 46
	x -= bw
	sc := "0." + strconv.Itoa(num)
	g := `<g transform="translate(` + strconv.Itoa(x) + ` ` + strconv.Itoa(y) + `) rotate(-4 ` + strconv.Itoa(bw/2) + ` ` + strconv.Itoa(bh/2) + `)" opacity="0.94">`
	g += `<rect x="0" y="0" width="` + strconv.Itoa(bw) + `" height="` + strconv.Itoa(bh) + `" rx="3" fill="none" stroke="` + col + `" stroke-width="3"/>`
	g += `<rect x="5" y="5" width="` + strconv.Itoa(bw-10) + `" height="` + strconv.Itoa(bh-10) + `" rx="2" fill="none" stroke="` + col + `" stroke-width="1.2"/>`
	g += `<use href="#` + id + `" transform="translate(14 35) scale(` + sc + `)" fill="` + col + `"/>`
	return g + `</g>`
}

func entries(c Cell) string {
	if len(c.Hashes) == 0 {
		if c.State == "grey" {
			return "no tx sent · " + trunc(c.Reason, 60)
		}
		return ""
	}
	s := "entry "
	for i, h := range c.Hashes {
		if i > 0 {
			s += " · "
		}
		s += h[:12] + "…"
	}
	if len(c.Hashes) == 2 && (c.State == "red" || c.State == "latent") {
		s += "  (two fresh clones)"
	}
	return s
}

func laneWord(l string) string {
	if l == "dev" {
		return "LOCAL LANE (GNODEV @ THE ONYX COMMIT) — NOT ONYX HASHES"
	}
	return strings.ToUpper(l)
}

func trunc(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

// fixFlip is the featured red row before and after its verified fix: the same
// impostor, LET IN on two clones as deployed, TURNED AWAY on a clone with the
// one-line edit the fix check applied (an attributed identity refusal, or no
// "fix verified" hash exists). "" when the row has no verified fix.
func fixFlip(a *Audit, r *Row) string {
	if !a.Curated || r.FixProof == "" {
		return ""
	}
	ci := -1
	for _, k := range cellCols(a)[1:] {
		if r.Cells[k].State == "red" && (ci < 0 || k == 3) { // the lured column first: it is the headline
			ci = k
		}
	}
	if ci < 0 {
		return ""
	}
	c := r.Cells[ci]
	w, h, mid := 760, 270, 380
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="` + strconv.Itoa(w) + `" height="` + strconv.Itoa(h) + `" viewBox="0 0 ` + strconv.Itoa(w) + ` ` + strconv.Itoa(h) + `">`)
	b.WriteString(`<defs><path id="li" d="` + stampLetIn + `"/><path id="ta" d="` + stampTurnedAway + `"/></defs>`)
	b.WriteString(`<rect width="100%" height="100%" fill="` + cWood + `"/>`)
	b.WriteString(`<rect x="8" y="8" width="` + strconv.Itoa(w-16) + `" height="` + strconv.Itoa(h-16) + `" fill="none" stroke="` + cRule + `" stroke-width="2"/>`)
	b.WriteString(svgText(28, 40, 13, cLantern, fontBody, "start", "ONE LINE CLOSES THE GATE · "+r.Func, ` letter-spacing="2"`))
	lane := "lane " + a.Lane
	if a.Lane == "dev" {
		lane = "local lane: gnodev at the Onyx commit, not Onyx hashes"
	}
	b.WriteString(svgText(28, 62, 13, cMuted, fontBody, "start", personaNames[ci]+" · "+lane, ` font-style="italic"`))
	b.WriteString(`<line x1="` + strconv.Itoa(mid) + `" y1="84" x2="` + strconv.Itoa(mid) + `" y2="204" stroke="` + cRule + `"/>`)
	// each stamp centred in its half; the entries under it, hashes on one
	// line and what they are on the next, so neither half runs into the other
	lc, rc := (28+mid)/2, (mid+w-28)/2
	b.WriteString(svgText(lc, 100, 17, cPaper, fontBody, "middle", "as deployed", ""))
	b.WriteString(stamp("red", lc+(stampLetInW*30/100+28)/2, 112))
	hs := "entry"
	for i, x := range c.Hashes {
		if i > 0 {
			hs += " ·"
		}
		hs += " " + trunc(x, 11)
	}
	b.WriteString(svgText(lc, 180, 12, cMuted, fontMono, "middle", hs, ""))
	b.WriteString(svgText(lc, 196, 12, cMuted, fontBody, "middle", "two fresh clones", ` font-style="italic"`))
	b.WriteString(svgText(rc, 100, 17, cPaper, fontBody, "middle", "one line changed", ""))
	b.WriteString(stamp("green", rc+(stampTurnedAwayW*26/100+28)/2, 112))
	b.WriteString(svgText(rc, 180, 12, cMuted, fontMono, "middle", "entry "+trunc(r.FixProof, 11), ""))
	b.WriteString(svgText(rc, 196, 12, cMuted, fontBody, "middle", "fixed clone, same attack", ` font-style="italic"`))
	b.WriteString(`<line x1="24" y1="216" x2="` + strconv.Itoa(w-24) + `" y2="216" stroke="` + cRule + `"/>`)
	if c.Class == "origin-trust" {
		const before, after = "unsafe.OriginCaller()", "cur.Previous().Address()"
		x1 := mid - 24
		b.WriteString(svgText(x1, 248, 16, stateColor("red"), fontMono, "end", before, ""))
		b.WriteString(`<line x1="` + strconv.Itoa(x1-len(before)*96/10) + `" y1="242" x2="` + strconv.Itoa(x1) + `" y2="242" stroke="` + stateColor("red") + `" stroke-width="2"/>`)
		b.WriteString(svgText(mid, 248, 16, cMuted, fontBody, "middle", "→", ""))
		b.WriteString(svgText(mid+24, 248, 16, "#3E9B67", fontMono, "start", after, ""))
	} else {
		b.WriteString(svgText(mid, 248, 16, "#3E9B67", fontMono, "middle", "+ whogoes.MustBeCaller(admin, cur)   // first statement", ""))
	}
	b.WriteString(`</svg>`)
	return b.String()
}
