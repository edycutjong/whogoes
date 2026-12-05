package gnokey

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/edycutjong/whogoes/internal/lane"
)

func read(t *testing.T, f string) string {
	b, err := os.ReadFile("testdata/" + f)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// Real receipts from the local lane: a p/whogoes refusal of a MsgRun, a
// successful MsgCall, and the P0a origin-guard refusal.
func TestParseReceipts(t *testing.T) {
	r := ParseReceipt(read(t, "refused-guard.txt"))
	if r.OK || r.Hash != "dPdHLTpZJgjJlgjB8+STGjZUqoYdcaAQ2fat8O7evrE=" || r.PanicMsg != "whogoes: refused: not a direct user call" ||
		r.PanicFrame != "MustBeDirectUser at gno.land/p/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/whogoes/whogoes.gno:68" || r.Height == 0 || r.GasUsed == 0 {
		t.Errorf("guard refusal: %+v", r)
	}
	r = ParseReceipt(read(t, "ok-call.txt"))
	if !r.OK || r.Hash != "O+jeWWfvS7tKKXZYKdG0t982d3b9JBiJumVfBzcxchk=" || r.PanicMsg != "" || r.Height == 0 {
		t.Errorf("ok call: %+v", r)
	}
	r = ParseReceipt(read(t, "refused-origin.txt"))
	if r.OK || r.PanicMsg != "unauthorized (origin)" || r.ErrorData != "unauthorized (origin)" ||
		r.PanicFrame != "SetAdminOrigin at gno.land/r/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/wgtpre/target/target.gno:42" {
		t.Errorf("origin refusal: %+v", r)
	}
}

// A registry write refused in simulation (-simulate test, local lane): gnokey
// prints an empty "TX HASH:" line followed by "--= Error =--". Nothing reached
// a block, so there is no hash and no height.
func TestParseSimulationRefusal(t *testing.T) {
	r := ParseReceipt(read(t, "sim-refused.txt"))
	if r.OK || r.Hash != "" || r.Height != 0 || r.ErrorData == "" {
		t.Errorf("simulation refusal parsed as a broadcast tx: hash %q height %d ok %v data %q", r.Hash, r.Height, r.OK, r.ErrorData)
	}
}

// A sequence race retried (real local-lane transcript, names neutralised):
// attempt 1 rejected by CheckTx, attempt 2 landed. The receipt is the landed
// tx — OK, hash, height — not the rejection (a2a r04).
func TestParseRetriedRace(t *testing.T) {
	full := read(t, "race-retried.txt")
	i := strings.Index(full, attempt2)
	r := landed(full[:i], full[i+len(attempt2):])
	if !r.OK || r.Hash != "AampfoyDpz9yHedqrls9qeMXjmXfYryZlYjVs8mHcS8=" || r.Height != 3 || r.ErrorData != "" {
		t.Errorf("landed retry parsed as failed: ok %v hash %q height %d data %q", r.OK, r.Hash, r.Height, r.ErrorData)
	}
	if !strings.Contains(r.Raw, "signature verification failed") {
		t.Error("the rejected first attempt must stay in Raw")
	}
	// the whole transcript parsed as one attempt is a failure — the old bug
	if ParseReceipt(full).OK {
		t.Error("combined transcript should not parse as OK")
	}
}

// A realm's panic text cannot forge a landed retry: the marker, "OK!" and a
// hash inside a refused tx's output leave it refused (a2a r04 QA).
func TestPanicTextCannotForgeLanded(t *testing.T) {
	forged := strings.Replace(read(t, "refused-origin.txt"), "panic: unauthorized (origin)",
		"panic: unauthorized (origin)"+attempt2+"OK!\nTX HASH:    AampfoyDpz9yHedqrls9qeMXjmXfYryZlYjVs8mHcS8=", 1)
	if !strings.Contains(forged, attempt2) {
		t.Fatal("fixture did not take the injection")
	}
	real := ParseReceipt(read(t, "refused-origin.txt")).Hash
	if r := landed("", forged); r.OK || r.Hash != real || real == "" {
		t.Errorf("forged marker made a refused tx OK or moved its hash: ok %v hash %q (real %q)", r.OK, r.Hash, real)
	}
}

// Height/WaitAbove against a fake RPC /status that advances on the 3rd poll.
func TestWaitAbove(t *testing.T) {
	n := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		n++
		h := 100
		if n >= 3 {
			h = 101
		}
		fmt.Fprintf(w, `{"result":{"sync_info":{"latest_block_height":"%d"}}}`, h)
	}))
	defer srv.Close()
	c := &Client{Lane: lane.Lane{Name: "fake", Remote: srv.URL}}
	h, err := c.Height()
	if err != nil || h != 100 {
		t.Fatalf("height %d %v", h, err)
	}
	got, err := c.WaitAbove(100, 5*time.Second)
	if err != nil || got != 101 {
		t.Fatalf("wait %d %v", got, err)
	}
	if _, err := c.WaitAbove(500, 900*time.Millisecond); err == nil {
		t.Fatal("a height that never arrives must time out")
	}
}

func TestSequenceRace(t *testing.T) {
	raced := "--= Error =--\nData: unauthorized error\nMsg Traces:\n    0  gno/tm2/pkg/std/errors.go:86 - signature verification failed; verify correct account, sequence, and chain-id\n"
	if !SequenceRace(raced) {
		t.Error("CheckTx signature rejection not seen as a sequence race")
	}
	onChain := "TX HASH:    abc=\n--= Error =--\nsignature verification failed"
	if SequenceRace(onChain) {
		t.Error("a tx with a hash is never re-sent")
	}
}
