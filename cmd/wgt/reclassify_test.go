package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/edycutjong/whogoes/internal/classify"
	"github.com/edycutjong/whogoes/internal/lane"
	"github.com/edycutjong/whogoes/internal/refusal"
)

// TestHeadReclassifiesCommittedRuns re-decides every committed row with this
// commit's classifier: classify.Classify on the row's recorded observations,
// then the cross-lane check against the plan the run was made from. The
// committed runs were made by v1.0.4 and earlier; this is what backs "HEAD
// changes no committed cell" (a2a r10). Observations, attributions and
// effects are as recorded: the refusal walk is not re-run here.
func TestHeadReclassifiesCommittedRuns(t *testing.T) {
	runs, err := filepath.Glob(filepath.Join("..", "..", "evidence", "runs", "*", "*", "run.json"))
	if err != nil {
		t.Fatal(err)
	}
	read := func(path string) (*RunRecord, error) {
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		var r RunRecord
		return &r, json.Unmarshal(b, &r)
	}
	files, rows, cells := 0, 0, 0
	var diffs []string
	for _, path := range runs {
		rec, err := read(path)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		if len(rec.Rows) == 0 {
			continue
		}
		files++
		l, err := lane.ByName(rec.Lane)
		if err != nil {
			t.Fatalf("%s: lane %q: %v", path, rec.Lane, err)
		}
		a := &auditor{l: l, rec: &RunRecord{MsgRunOpen: rec.MsgRunOpen}}
		if rec.PlanFrom != "" {
			sample := filepath.Base(filepath.Dir(path))
			plan, err := read(filepath.Join("..", "..", "evidence", "runs", rec.PlanFrom, sample, "run.json"))
			if err != nil {
				t.Fatalf("%s: plan %s: %v", path, rec.PlanFrom, err)
			}
			a.plan = plan
		}
		for _, rr := range rec.Rows {
			rows++
			res := classify.Classify(rr.Row)
			a.laneCheck(&res)
			for _, p := range classify.Personas {
				want, got := rr.Result.Cells[p].Token(), res.Cells[p].Token()
				if want == "" && got == "" {
					continue
				}
				cells++
				if want != got {
					rel, _ := filepath.Rel(filepath.Join("..", ".."), path)
					diffs = append(diffs, rel+" "+rr.Row.Func+" "+p+": committed "+want+", HEAD "+got)
				}
			}
		}
	}
	if files < 70 {
		t.Fatalf("read %d committed runs with rows; want the 72 in evidence/runs", files)
	}
	sort.Strings(diffs)
	t.Logf("%d runs · %d rows · %d cells re-decided · %d differ", files, rows, cells, len(diffs))
	if len(diffs) > 0 {
		t.Errorf("HEAD decides %d committed cells differently:\n%s", len(diffs), strings.Join(diffs, "\n"))
	}
}

// TestHeadRewalksCommittedRefusalSites re-runs this commit's refusal walk on
// every committed run's first clone source (gen/NNN-clone: the target's code
// with sandbox addresses, the lines the walk reads) and compares the kind of
// each panic site with the kind the run recorded. Lines can shift with the
// rewrite, so sites are matched by function, message and order (a2a r10).
func TestHeadRewalksCommittedRefusalSites(t *testing.T) {
	runs, err := filepath.Glob(filepath.Join("..", "..", "evidence", "runs", "*", "*", "run.json"))
	if err != nil {
		t.Fatal(err)
	}
	key := func(s refusal.Site) string { return s.Func + "\x00" + s.Message + "\x00" + s.Kind }
	walked, sites := 0, 0
	var diffs []string
	for _, path := range runs {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var rec struct {
			Sites []refusal.Site `json:"refusal_sites"`
		}
		if err := json.Unmarshal(b, &rec); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		clones, _ := filepath.Glob(filepath.Join(filepath.Dir(path), "gen", "*-clone"))
		if len(rec.Sites) == 0 || len(clones) == 0 {
			continue
		}
		sort.Strings(clones)
		srcs, _ := filepath.Glob(filepath.Join(clones[0], "*.gno"))
		files := map[string]string{}
		for _, f := range srcs {
			if strings.HasSuffix(f, "_test.gno") || strings.HasSuffix(f, "_filetest.gno") {
				continue
			}
			c, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			files[filepath.Base(f)] = string(c)
		}
		got, err := refusal.Sites(files)
		if err != nil {
			t.Fatalf("%s: %v", clones[0], err)
		}
		walked++
		var want, have []string
		for _, s := range rec.Sites {
			want = append(want, key(s))
		}
		for _, s := range got {
			have = append(have, key(s))
		}
		sites += len(want)
		if strings.Join(want, "\n") != strings.Join(have, "\n") {
			rel, _ := filepath.Rel(filepath.Join("..", ".."), clones[0])
			diffs = append(diffs, rel+":\n  recorded "+strings.ReplaceAll(strings.Join(want, " | "), "\x00", "/")+
				"\n  HEAD     "+strings.ReplaceAll(strings.Join(have, " | "), "\x00", "/"))
		}
	}
	if walked < 50 {
		t.Fatalf("re-walked %d committed clone sources; want the committed runs", walked)
	}
	t.Logf("%d clone sources re-walked · %d recorded panic sites · %d sources differ", walked, sites, len(diffs))
	if len(diffs) > 0 {
		t.Errorf("HEAD's refusal walk differs on %d committed sources:\n%s", len(diffs), strings.Join(diffs, "\n"))
	}
}
