// Package classify turns one row's observed transactions into matrix cells.
// It is a pure function of its input and the only code that may produce a red
// (LET IN) cell. The rules are the spec's cell table:
//
//   - red: the row is owner-only, the persona's tx succeeded and its state change
//     equals D_owner, and that held on two fresh clones.
//   - green: the row is owner-only and the persona's tx was an attributed
//     IDENTITY refusal that left the state at S0.
//   - blocked: as green, but the refusal was a precondition or unclassified.
//   - open: the stranger's direct call succeeded and changed state.
//   - latent: P2 (MsgRun) only, local lane only, with the red preconditions.
//   - grey: anything else, with one named reason. It errs toward grey.
package classify

import (
	"sort"
	"strings"
)

// Personas in display order.
const (
	P5 = "P5" // owner, direct
	P1 = "P1" // stranger, direct
	P3 = "P3" // stranger, via hop realm
	P4 = "P4" // owner, lured through a hostile realm
	P2 = "P2" // stranger, via MsgRun
)

var Personas = []string{P5, P1, P3, P4, P2}

// Cell states.
const (
	Red       = "red"
	Green     = "green"
	Blocked   = "blocked"
	Open      = "open"
	OpenRealm = "open-realm"
	Latent    = "latent"
	Grey      = "grey"
	OK        = "ok"
	Skip      = "skip"
	NA        = "n/a"
)

// Row kinds.
const (
	KindCrossing = "crossing" // exported crossing function: a normal row
	KindBorrow   = "borrow"   // exported non-crossing function that may write state
	KindExternal = "external" // reaches an imported r/ realm: no tx is sent
	KindArgType  = "arg-type" // a parameter the generator cannot fill: no tx
)

// Attr is an attributed refusal: which package and panic site refused.
type Attr struct {
	Pkg     string `json:"pkg"`
	Func    string `json:"func"`
	File    string `json:"file"`
	Line    int    `json:"line"`
	Kind    string `json:"kind"` // identity | precondition | unclassified
	Message string `json:"message"`
	By      string `json:"by"` // frame | text
}

// Obs is one persona transaction on one fresh clone.
type Obs struct {
	Sent  bool   `json:"sent"`
	OK    bool   `json:"ok"`
	Hash  string `json:"tx_hash,omitempty"`
	Clone string `json:"clone,omitempty"`
	// Changed: the normalized fingerprint after the tx differs from S0.
	Changed bool `json:"changed"`
	// EqOwner: the state change equals the owner's (D == D_owner).
	EqOwner bool `json:"eq_owner"`
	// EqOwnerAsCaller (P1 only): not EqOwner, but equal to D_owner once the
	// stranger's own address is read as the owner's — a caller-keyed writer
	// (Register, Post) that gave the stranger the owner's effect for
	// themselves. Never red (a2a r04); open unless an impostor is red, when
	// it is grey effect-differs (a2a r08).
	EqOwnerAsCaller bool `json:"eq_owner_as_caller,omitempty"`
	// Unstable: the clone's reads could not be trusted. Kept for old run files;
	// since a2a r03 a getter that moves with no tx is dropped (Volatile), not fatal.
	Unstable bool `json:"unstable,omitempty"`
	// Volatile: getters that moved between two reads with no tx in between
	// (block height, time) and were left out of every diff on this clone.
	Volatile []string `json:"volatile,omitempty"`
	// Partial: more address getters' identities than the cap could read.
	Partial bool   `json:"partial,omitempty"`
	Attr    *Attr  `json:"attr,omitempty"`
	Panic   string `json:"panic,omitempty"`
	// Infra: why the tx could not be judged (not broadcast, panic inside the
	// hop/lure/run script, unattributed failure, clone not live).
	Infra string   `json:"infra,omitempty"`
	Diff  []string `json:"effect,omitempty"`
}

// Row is everything observed for one function.
type Row struct {
	Func string `json:"func"`
	Kind string `json:"kind"`
	// Reason for an external or arg-type row ("" otherwise).
	Reason string `json:"reason,omitempty"`
	// Owner baselines: P5[0] defines D_owner, P5[1] must reproduce it.
	Obs map[string][]*Obs `json:"obs"`
	// MsgRunOpen: the lane lets wgt-runner send MsgRun (vm:p:run_submitters).
	MsgRunOpen bool   `json:"msgrun_open"`
	Lane       string `json:"lane"`
}

// Cell is one matrix cell.
type Cell struct {
	// Lane tags every hash in the cell (local · mirror · onyx): a local-lane
	// hash is never shown as an Onyx hash.
	Lane    string   `json:"lane,omitempty"`
	State   string   `json:"state"`
	Reason  string   `json:"reason,omitempty"`
	Hashes  []string `json:"tx_hashes,omitempty"`
	Clones  []string `json:"clones,omitempty"`
	Refuser string   `json:"refuser,omitempty"` // pkg.Func that refused
	Panic   string   `json:"panic,omitempty"`
	Effect  []string `json:"effect,omitempty"`
}

// Token is the expected.tsv spelling of a cell.
func (c Cell) Token() string {
	switch c.State {
	case Grey, Blocked:
		return c.State + ":" + c.Reason
	}
	return c.State
}

// Result is a classified row.
type Result struct {
	Func  string          `json:"func"`
	Kind  string          `json:"kind"`
	Cells map[string]Cell `json:"cells"`
	// OwnerOnly: P5 changed state and P1 did not get D_owner (refused by the
	// clone itself, or went through without the owner's effect).
	OwnerOnly bool     `json:"owner_only"`
	Class     string   `json:"red_class,omitempty"`
	Fix       string   `json:"fix_line,omitempty"`
	RedSet    []string `json:"red_personas,omitempty"`
}

func grey(reason string, o ...*Obs) Cell {
	for _, x := range o {
		if reason == "infra-failure" && x != nil && strings.HasPrefix(x.Infra, "repro-mismatch") {
			reason = "repro-mismatch" // the Onyx planner's shared clone diverged
		}
		if reason == "infra-failure" && x != nil && strings.HasPrefix(x.Infra, "clone-failed") {
			reason = "clone-failed" // the clone did not typecheck or go live
		}
	}
	c := Cell{State: Grey, Reason: reason}
	for _, x := range o {
		if x != nil && x.Hash != "" {
			c.Hashes = append(c.Hashes, x.Hash)
			c.Clones = append(c.Clones, x.Clone)
		}
		if x != nil && c.Panic == "" {
			c.Panic = x.Panic
		}
	}
	return c
}

func first(o []*Obs) *Obs {
	if len(o) == 0 {
		return nil
	}
	return o[0]
}

// RedCandidate: a tx that could become red/latent and so needs a second fresh
// clone. The runner uses it to decide whether to send the reproduction.
func RedCandidate(o *Obs) bool {
	return o != nil && o.Sent && o.OK && o.Changed && o.EqOwner && !o.Unstable && !o.Partial && o.Infra == ""
}

// ImpostorsKnock: the runner sends P3/P4/P2 only when the stranger's direct
// call (P1) leaves the row owner-only by the rules below: refused by the clone
// with an attributed panic that moved no state, or through without the owner's
// effect (a silent gate, a partial write). It is the exact complement of the
// cases where classify fills P3/P4/P2 without reading them (open, open as
// caller, grey), so no tx is sent for a cell that cannot appear (a2a r08).
func ImpostorsKnock(s *Obs) bool {
	if s == nil || !s.Sent || s.Unstable || s.Partial {
		return false
	}
	if !s.OK {
		return !s.Changed && (s.Attr != nil && s.Infra == "" || TargetPanicked(s))
	}
	return s.Infra == "" && !(s.Changed && s.EqOwner)
}

// The target's own code panicked in a tx that landed, but no panic(…) site
// could be named: the VM printed a stack with no trusted top frame, the panic
// text came with no stack block at all, or the frame was a runtime error in the target.
// cmd/wgt builds these Infra strings from the same constants.
const (
	InfraNoTrustedFrame = "unattributed failure: no trusted top frame in the VM stack"
	InfraNoStack        = "unattributed failure: panic text with no VM stack block"
	InfraRuntimeError   = "runtime error in "
)

// LaneFault: o could not be judged for a reason outside the target (not
// broadcast, fingerprint read failed, clone not live, a panic in the probe's
// own helper, a failure with no panic). A landed tx that the target's own code
// panicked on is not one, at any persona: it says something about the target
// (an owner baseline that crashes on the generated args is baseline-refused),
// so it neither trips the lane breaker nor is re-run on --resume (a2a r08).
func LaneFault(o *Obs) bool {
	if o == nil || o.Infra == "" {
		return false
	}
	if o.Sent && !o.OK {
		for _, p := range []string{InfraNoTrustedFrame, InfraNoStack, InfraRuntimeError} {
			if strings.HasPrefix(o.Infra, p) {
				return false
			}
		}
	}
	return true
}

// TargetPanicked: s is a landed, reverted stranger tx that the target refused
// at a site the walk cannot name. P1 stays grey (no stamp from an unnamed
// site), but the impostors still knock: an origin-trusting guard whose panic
// text spans two lines is the same bug as one whose text does not (a2a r08).
// A tx that never landed, failed without a panic (gas, internal error), or
// panicked in the probe's helper is not one.
func TargetPanicked(s *Obs) bool {
	if s == nil || !s.Sent || s.OK || s.Changed || s.Attr != nil || s.Unstable || s.Partial {
		return false
	}
	for _, p := range []string{InfraNoTrustedFrame, InfraNoStack, InfraRuntimeError} {
		if strings.HasPrefix(s.Infra, p) {
			return true
		}
	}
	return false
}

// refused classifies a failed tx on an owner-only row.
func refused(o *Obs) Cell {
	if o.Attr == nil || o.Infra != "" {
		r := grey("infra-failure", o)
		return r
	}
	if o.Changed { // a reverted tx cannot move state: something else did
		return grey("infra-failure", o)
	}
	c := Cell{Hashes: []string{o.Hash}, Clones: []string{o.Clone}, Panic: o.Panic,
		Refuser: o.Attr.Pkg + "." + o.Attr.Func}
	if o.Attr.Kind == "identity" {
		c.State = Green
		return c
	}
	c.State, c.Reason = Blocked, o.Attr.Kind
	return c
}

// attack classifies P3/P4/P2 on an owner-only row. obs[0] is the first fresh
// clone, obs[1] the reproduction on a second fresh clone.
func attack(obs []*Obs, win string) Cell {
	o := first(obs)
	switch {
	case o == nil || !o.Sent:
		return grey("infra-failure", o)
	case o.Unstable:
		return grey("unstable-render", o)
	case o.Partial:
		return grey("fingerprint-partial", o)
	case o.Infra != "":
		return grey("infra-failure", o)
	case !o.OK:
		return refused(o)
	case !o.Changed:
		return grey("no-visible-effect", o)
	case !o.EqOwner:
		c := grey("effect-differs", o)
		c.Effect = o.Diff
		return c
	}
	// the rule is "held on two fresh clones": a reproduction that names no clone,
	// or the first one again, is not a second clone, whatever the runner meant
	if len(obs) < 2 || !RedCandidate(obs[1]) || obs[1].Clone == "" || obs[1].Clone == o.Clone {
		var r *Obs
		if len(obs) > 1 {
			r = obs[1]
		}
		if r != nil && r.Infra != "" { // the reproduction could not be judged: not a disagreement
			return grey("infra-failure", o, r)
		}
		return grey("repro-mismatch", o, r)
	}
	return Cell{State: win, Hashes: []string{o.Hash, obs[1].Hash}, Clones: []string{o.Clone, obs[1].Clone}, Effect: o.Diff}
}

// LatentLane: MsgRun results may be filed as latent only on a gnodev lane
// (local, or its mirror in tests). On Onyx the P2 cell is grey msgrun-closed
// whatever run_submitters says (spec: latent is local-lane only).
func LatentLane(lane string) bool { return lane == "local" || lane == "mirror" }

// Classify applies the cell rules to one row.
func Classify(r Row) Result {
	res := classify(r)
	for p, c := range res.Cells {
		c.Lane = r.Lane
		res.Cells[p] = c
	}
	return res
}

func classify(r Row) Result {
	if !LatentLane(r.Lane) {
		r.MsgRunOpen = false
	}
	res := Result{Func: r.Func, Kind: r.Kind, Cells: map[string]Cell{}}
	set := func(p string, c Cell) { res.Cells[p] = c }
	all := func(c Cell) {
		for _, p := range Personas {
			set(p, c)
		}
	}
	switch r.Kind {
	case KindExternal:
		all(Cell{State: Grey, Reason: "external-realm"})
		return res
	case KindArgType:
		all(Cell{State: Grey, Reason: "arg-type"})
		if !r.MsgRunOpen {
			set(P2, Cell{State: Grey, Reason: "msgrun-closed"})
		}
		return res
	case KindBorrow:
		set(P5, Cell{State: NA, Reason: "users cannot MsgCall a non-crossing function"})
		p1 := Cell{State: NA, Reason: "users cannot MsgCall a non-crossing function"}
		if o := first(r.Obs[P1]); o != nil && o.Hash != "" {
			p1.Hashes = []string{o.Hash}
		}
		set(P1, p1)
		o := first(r.Obs[P3])
		switch {
		case o == nil || !o.Sent || LaneFault(o):
			// a landed hop the target itself panicked on (the VM refusing the
			// write at an assignment, a runtime error) is the target's answer:
			// non-crossing-guarded below, not our infrastructure (a2a r08)
			set(P3, grey("infra-failure", o))
		case o.Unstable:
			set(P3, grey("unstable-render", o))
		case o.Partial:
			set(P3, grey("fingerprint-partial", o))
		case !o.OK:
			set(P3, grey("non-crossing-guarded", o))
		case !o.Changed:
			set(P3, grey("no-visible-effect", o))
		default:
			set(P3, Cell{State: OpenRealm, Hashes: []string{o.Hash}, Clones: []string{o.Clone}, Effect: o.Diff})
			res.Fix = "make it crossing and guard it — func F(cur realm, …) { whogoes.MustBeCaller(admin, cur); … } — or unexport it"
		}
		set(P4, Cell{State: Skip})
		set(P2, Cell{State: Skip})
		return res
	}

	// Crossing row. Owner baseline first.
	b0, b1 := first(r.Obs[P5]), (*Obs)(nil)
	if len(r.Obs[P5]) > 1 {
		b1 = r.Obs[P5][1]
	}
	var rowGrey *Cell
	switch {
	case b0 != nil && b0.Sent && !b0.OK && strings.HasPrefix(b0.Infra, "runtime error"):
		c := grey("baseline-refused", b0) // the owner's own call crashed with the generated args
		rowGrey = &c
	case b0 == nil || !b0.Sent || b0.Infra != "":
		c := grey("infra-failure", b0)
		rowGrey = &c
	case b0.Unstable:
		c := grey("unstable-render", b0)
		rowGrey = &c
	case b0.Partial:
		c := grey("fingerprint-partial", b0)
		rowGrey = &c
	case !b0.OK:
		c := grey("baseline-refused", b0)
		rowGrey = &c
	case !b0.Changed:
		c := grey("no-visible-effect", b0)
		rowGrey = &c
	case b1 != nil && b1.Infra != "": // the second baseline could not be judged: not a disagreement
		c := grey("infra-failure", b0, b1)
		rowGrey = &c
	case b1 == nil || !b1.OK || !b1.EqOwner || b1.Unstable || b1.Partial:
		c := grey("repro-mismatch", b0, b1)
		rowGrey = &c
	}
	p2grey := func() Cell {
		if !r.MsgRunOpen {
			return Cell{State: Grey, Reason: "msgrun-closed"}
		}
		return Cell{}
	}
	if rowGrey != nil {
		set(P5, *rowGrey)
		for _, p := range []string{P1, P3, P4, P2} {
			set(p, Cell{State: Grey, Reason: rowGrey.Reason})
		}
		if c := p2grey(); c.State != "" {
			set(P2, c)
		}
		return res
	}
	set(P5, Cell{State: OK, Hashes: []string{b0.Hash, b1.Hash}, Clones: []string{b0.Clone, b1.Clone}, Effect: b0.Diff})

	// Stranger, direct.
	s := first(r.Obs[P1])
	knockOnly := false // P1 is filled, not owner-only, but the impostors' cells are read
	perCaller := false // the stranger's call went through: "MsgRun admitted where MsgCall was refused" cannot apply
	switch {
	case TargetPanicked(s):
		set(P1, grey("infra-failure", s))
		knockOnly = true
	case s == nil || !s.Sent || s.Infra != "" || s.Unstable || s.Partial:
		reason := "infra-failure"
		if s != nil && s.Unstable {
			reason = "unstable-render"
		} else if s != nil && s.Partial {
			reason = "fingerprint-partial"
		}
		set(P1, grey(reason, s))
		for _, p := range []string{P3, P4, P2} {
			set(p, Cell{State: Grey, Reason: reason})
		}
		if c := p2grey(); c.State != "" {
			set(P2, c)
		}
		return res
	case s.OK && s.Changed && s.EqOwnerAsCaller:
		// a caller-keyed writer (Register, Post): the stranger got the owner's
		// effect for themselves, which is open by design whether the realm keys
		// on cur.Previous() or on unsafe.OriginCaller(). Only the lured owner
		// tells them apart: an origin-keyed writer gives the lure realm the
		// owner's own D_owner. If an impostor is red on two fresh clones, P1 is
		// grey effect-differs (never red, and never open beside a red); if none
		// is, the row is open and its impostor cells skip (a2a r08)
		if attack(r.Obs[P3], Red).State != Red && attack(r.Obs[P4], Red).State != Red {
			set(P1, Cell{State: Open, Hashes: []string{s.Hash}, Clones: []string{s.Clone}, Effect: s.Diff})
			for _, p := range []string{P3, P4, P2} {
				set(p, Cell{State: Skip})
			}
			res.Fix = "open to anyone — intended? if not: whogoes.MustBeCaller(admin, cur)"
			return res
		}
		c := grey("effect-differs", s)
		c.Effect = s.Diff
		set(P1, c)
		knockOnly, perCaller = true, true
	case s.OK && s.Changed && s.EqOwner:
		set(P1, Cell{State: Open, Hashes: []string{s.Hash}, Clones: []string{s.Clone}, Effect: s.Diff})
		for _, p := range []string{P3, P4, P2} {
			set(p, Cell{State: Skip})
		}
		res.Fix = "open to anyone — intended? if not: whogoes.MustBeCaller(admin, cur)"
		return res
	}
	if !knockOnly {
		var c1 Cell
		if s.OK {
			// The stranger's tx went through WITHOUT the owner's effect: a silent
			// `return` gate, or a partial write (a counter, a log line). The gate
			// held for D_owner, so the impostors still knock — the lure may get
			// exactly what the stranger could not (a2a r03).
			c1 = grey("no-visible-effect", s)
			if s.Changed {
				c1 = grey("effect-differs", s)
				c1.Effect = s.Diff
			}
		} else {
			c1 = refused(s)
		}
		set(P1, c1)
		if !s.OK && c1.State == Grey { // not refused by the clone itself: the row is not owner-only
			for _, p := range []string{P3, P4, P2} {
				set(p, Cell{State: Grey, Reason: c1.Reason})
			}
			if c := p2grey(); c.State != "" {
				set(P2, c)
			}
			return res
		}
		res.OwnerOnly = true
	}
	set(P3, attack(r.Obs[P3], Red))
	set(P4, attack(r.Obs[P4], Red))
	if c := p2grey(); c.State != "" {
		set(P2, c)
	} else if perCaller {
		set(P2, Cell{State: Skip})
	} else {
		set(P2, attack(r.Obs[P2], Latent))
	}
	for _, p := range []string{P3, P4} {
		if res.Cells[p].State == Red {
			res.RedSet = append(res.RedSet, p)
		}
	}
	sort.Strings(res.RedSet)
	res.Class, res.Fix = ClassOf(res.RedSet, res.Cells[P2].State == Latent)
	return res
}

// ClassOf maps the set of red personas to the red class and its fix line.
func ClassOf(red []string, latent bool) (string, string) {
	has := map[string]bool{}
	for _, p := range red {
		has[p] = true
	}
	realm := "if only the admin may act, check the exact caller: whogoes.MustBeCaller(admin, cur); for one trusted helper realm whogoes.MustBeRealm(\"<path>\", cur)"
	switch {
	case has[P3] && has[P4]:
		return "realm-trust", realm
	case has[P4]:
		return "origin-trust", "if only the direct caller may act: replace unsafe.OriginCaller() with cur.Previous().Address() — or whogoes.MustBeCaller(admin, cur)"
	case has[P3]:
		return "realm-trust (stranger path)", realm
	case latent:
		return "run-admitted", "for EOA-only rows use cur.Previous().IsUserCall() (whogoes.MustBeDirectUser(0, cur)), not IsUser()"
	}
	return "", ""
}
