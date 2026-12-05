package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// cmdExpect compares every <run-dir>/<sample>/matrix.tsv with the A6 oracle
// (samples/expected.tsv). It counts false reds (red where the oracle says not
// red), false greens, and every other cell mismatch, writes compare.txt into
// the run dir, and fails unless the matrices match exactly.
func cmdExpect(args []string) error {
	fs := flag.NewFlagSet("expect", flag.ExitOnError)
	laneName := fs.String("lane", "local", "local|onyx|mirror (picks the oracle's P2 column; mirror is gnodev, so P2_local)")
	exp := fs.String("expected", "", "expected table (default <repo>/samples/expected.tsv)")
	pos, err := parse(fs, args)
	if err != nil || len(pos) != 1 {
		usage()
	}
	if *exp == "" {
		*exp = filepath.Join(repoRoot(), "samples", "expected.tsv")
	}
	col := *laneName
	if col == "mirror" {
		col = "local" // a second gnodev: MsgRun is open there as on the local lane
	}
	want, err := readTSV(*exp, "P2_"+col)
	if err != nil {
		return err
	}
	files, _ := filepath.Glob(filepath.Join(pos[0], "*", "matrix.tsv"))
	got := map[string][]string{}
	for _, f := range files {
		m, err := readTSV(f, "P2_*")
		if err != nil {
			return err
		}
		for k, v := range m {
			got[k] = v
		}
	}
	cols := []string{"P5_owner", "P1_stranger", "P3_hop", "P4_lured", "P2_" + col}
	var keys []string
	for k := range want {
		keys = append(keys, k)
	}
	for k := range got {
		if _, ok := want[k]; !ok {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	var b strings.Builder
	match, falseRed, falseGreen, other, cells := 0, 0, 0, 0, 0
	for _, k := range keys {
		w, g := want[k], got[k]
		if w == nil || g == nil {
			other++
			fmt.Fprintf(&b, "MISSING\t%s\texpected=%v\tgot=%v\n", k, w != nil, g != nil)
			continue
		}
		rowOK := true
		for i, c := range cols {
			cells++
			if w[i] == g[i] {
				continue
			}
			rowOK = false
			kind := "MISMATCH"
			switch {
			case g[i] == "red" || g[i] == "latent":
				kind, falseRed = "FALSE-RED", falseRed+1
			case g[i] == "green":
				kind, falseGreen = "FALSE-GREEN", falseGreen+1
			case w[i] == "red" || w[i] == "latent":
				kind = "MISSED-RED"
				other++
			default:
				other++
			}
			fmt.Fprintf(&b, "%s\t%s\t%s\texpected=%s\tgot=%s\n", kind, k, c, w[i], g[i])
		}
		if rowOK {
			match++
		}
	}
	sum := fmt.Sprintf("%d/%d rows match · %d cells compared · %d false red · %d false green · %d other mismatches (lane %s, %d matrices)\n",
		match, len(keys), cells, falseRed, falseGreen, other, *laneName, len(files))
	report := sum + b.String()
	os.WriteFile(filepath.Join(pos[0], "compare.txt"), []byte(report), 0o644)
	fmt.Print(report)
	if match != len(keys) || len(keys) == 0 {
		return fmt.Errorf("matrix does not match the oracle")
	}
	return nil
}

// readTSV maps "sample/function" → the five lane cells.
func readTSV(path, p2col string) (map[string][]string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	out := map[string][]string{}
	var hdr []string
	for _, l := range strings.Split(string(b), "\n") {
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		f := strings.Split(l, "\t")
		if hdr == nil {
			hdr = f
			continue
		}
		idx := map[string]int{}
		for i, h := range hdr {
			idx[h] = i
		}
		var cells []string
		for _, c := range []string{"P5_owner", "P1_stranger", "P3_hop", "P4_lured", p2col} {
			if c == "P2_*" { // a run's own matrix has exactly one P2 column
				for h := range idx {
					if strings.HasPrefix(h, "P2_") {
						c = h
					}
				}
			}
			i, ok := idx[c]
			if !ok || i >= len(f) {
				return nil, fmt.Errorf("%s: no column %s", path, c)
			}
			cells = append(cells, strings.TrimSpace(f[i]))
		}
		out[f[0]+"/"+f[1]] = cells
	}
	return out, nil
}
