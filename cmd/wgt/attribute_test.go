package main

import (
	"os"
	"strings"
	"testing"

	"github.com/edycutjong/whogoes/internal/analyze"
	"github.com/edycutjong/whogoes/internal/fetch"
	"github.com/edycutjong/whogoes/internal/gnokey"
	"github.com/edycutjong/whogoes/internal/refusal"
)

func receipt(t *testing.T, name string) gnokey.Receipt {
	b, err := os.ReadFile("../../internal/gnokey/testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return gnokey.ParseReceipt(string(b))
}

func sitesOf(t *testing.T, dir string) []refusal.Site {
	files, err := fetch.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	s, err := refusal.Sites(fetch.GnoFiles(files))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

const dep = "g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94"

// A refusal whose panic frame is in an imported p/ package is attributed to
// that package and function (real receipt: MsgRun refused by MustBeDirectUser).
func TestAttributeFrameInGuardPackage(t *testing.T) {
	guard := "gno.land/p/" + dep + "/whogoes"
	a := &auditor{rep: &analyze.Report{Package: "guarded"}, psites: map[string][]refusal.Site{guard: sitesOf(t, "../../gno/p/whogoes")}}
	at, infra := a.attribute(receipt(t, "refused-guard.txt"), analyze.Func{Name: "SetDirect"},
		"gno.land/r/"+dep+"/wgtguard1796429838/guarded", "gno.land/e/g1rjamajw93zr586037wzujj9ckqaluf4rlvpvkv/run")
	if infra != "" || at == nil || at.Pkg != guard || at.Func != "MustBeDirectUser" || at.Kind != "identity" || at.By != "frame" {
		t.Fatalf("attr %+v infra %q", at, infra)
	}
}

// A frame in the clone at a panic(…) site takes that site's kind.
func TestAttributeFrameInClone(t *testing.T) {
	sites := sitesOf(t, "../../evidence/precheck/realms/target")
	a := &auditor{rep: &analyze.Report{Package: "target"}, sites: sites, psites: map[string][]refusal.Site{}}
	at, infra := a.attribute(receipt(t, "refused-origin.txt"), analyze.Func{Name: "SetAdminOrigin"},
		"gno.land/r/"+dep+"/wgtpre/target", "")
	if infra != "" || at == nil || at.Func != "SetAdminOrigin" || at.Line != 42 || at.Kind != "identity" {
		t.Fatalf("attr %+v infra %q", at, infra)
	}
	// the same receipt seen from a different clone path: the panic is in an
	// unexpected package, so it is never attributed
	if at, infra := a.attribute(receipt(t, "refused-origin.txt"), analyze.Func{Name: "SetAdminOrigin"}, "gno.land/r/x/other/target", ""); at != nil || infra == "" {
		t.Fatalf("foreign frame attributed: %+v", at)
	}
}

// A panic inside the probe's own hop is infra, never green.
func TestAttributeHelperPanic(t *testing.T) {
	r := gnokey.ParseReceipt("--= Error =--\n    0  errors.go:103 - VM panic: boom\nStacktrace:\npanic: boom\nF at gno.land/r/h/w1x1/tokhop/tokhop.gno:7\n")
	a := &auditor{rep: &analyze.Report{Package: "tok"}, psites: map[string][]refusal.Site{}}
	if at, infra := a.attribute(r, analyze.Func{Name: "F"}, "gno.land/r/o/w1x1/tok", "gno.land/r/h/w1x1/tokhop"); at != nil || !strings.Contains(infra, "helper") {
		t.Fatalf("attr %+v infra %q", at, infra)
	}
}

// Without a frame, panic text must match a constant panic site in the
// function's reach; otherwise the failure is unattributed.
func TestAttributeText(t *testing.T) {
	a := &auditor{rep: &analyze.Report{Package: "tok"}, psites: map[string][]refusal.Site{},
		sites: []refusal.Site{{Func: "Mint", Message: "unauthorized", Kind: "identity"}, {Func: "helper", Message: "short", Kind: "precondition"},
			{Func: "Other", Message: "nope", Kind: "identity"}, {Func: "Mint", Message: "bad: ", Prefix: true, Kind: "precondition"}}}
	f := analyze.Func{Name: "Mint", Reach: []string{"helper"}}
	for msg, want := range map[string]string{"unauthorized": "identity", "short": "precondition", "bad: 7": "precondition", "nope": "", "out of gas": ""} {
		at, _ := a.attribute(gnokey.Receipt{PanicMsg: msg}, f, "c", "")
		got := ""
		if at != nil {
			got = at.Kind
		}
		if got != want {
			t.Errorf("%q: kind %q, want %q", msg, got, want)
		}
	}
}

// A frame in the clone that is not on a panic(…) site is a runtime error
// (nil dereference, index out of range): never a refusal, so it can never
// make a row owner-only (QA r1 J5).
func TestAttributeRuntimeErrorIsInfra(t *testing.T) {
	r := gnokey.ParseReceipt("--= Error =--\n    0  errors.go:103 - VM panic: index out of range\nStacktrace:\npanic: index out of range\nTransfer at gno.land/r/o/w1x1/tok/tok.gno:99\n")
	a := &auditor{rep: &analyze.Report{Package: "tok"}, psites: map[string][]refusal.Site{},
		sites: []refusal.Site{{Func: "Transfer", File: "tok.gno", Line: 12, Message: "insufficient balance", Kind: "precondition"}}}
	if at, infra := a.attribute(r, analyze.Func{Name: "Transfer"}, "gno.land/r/o/w1x1/tok", ""); at != nil || !strings.Contains(infra, "runtime error") {
		t.Fatalf("runtime error attributed: %+v %q", at, infra)
	}
}

// A panic text that prints a frame-shaped line on its own is never attributed,
// even when the forged frame names a real identity panic site in the clone: the
// cell can only go grey, never green (a2a r07).
func TestAttributeForgedFrameIsUnattributed(t *testing.T) {
	sites := sitesOf(t, "../../evidence/precheck/realms/target")
	a := &auditor{rep: &analyze.Report{Package: "target"}, sites: sites, psites: map[string][]refusal.Site{}}
	clone := "gno.land/r/" + dep + "/wgtpre/target"
	b, err := os.ReadFile("../../internal/gnokey/testdata/refused-origin.txt")
	if err != nil {
		t.Fatal(err)
	}
	// a non-identity panic whose text carries the identity site's frame line
	forged := strings.ReplaceAll(string(b), "unauthorized (origin)", "amount too large\nSetAdminOrigin at "+clone+"/target.gno:42")
	at, infra := a.attribute(gnokey.ParseReceipt(forged), analyze.Func{Name: "SetAdminOrigin"}, clone, "")
	if at != nil || !strings.Contains(infra, "no trusted top frame") {
		t.Fatalf("forged frame attributed: %+v %q", at, infra)
	}
}
