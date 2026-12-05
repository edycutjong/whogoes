package gnokey

import (
	"os"
	"testing"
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
	r := ParseReceipt(read(t, "race-retried.txt"))
	if !r.OK || r.Hash != "AampfoyDpz9yHedqrls9qeMXjmXfYryZlYjVs8mHcS8=" || r.Height != 3 || r.ErrorData != "" {
		t.Errorf("landed retry parsed as failed: ok %v hash %q height %d data %q", r.OK, r.Hash, r.Height, r.ErrorData)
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
