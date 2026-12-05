// Package guarded is a test fixture for p/whogoes: one function per guard, plus
// one that trusts the transaction origin, so the filetests can show the attack
// the guards stop. Never deployed.
package guarded

import (
	"chain"
	"chain/runtime/unsafe"

	"gno.land/p/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/whogoes"
)

const owner = address("g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug")

var (
	byCaller int
	byRealm  int
	byUser   int
	byOrigin address = owner
	lastUser address
)

// SetCaller: only the owner, as the immediate caller.
func SetCaller(cur realm, n int) {
	whogoes.MustBeCaller(owner, cur)
	byCaller = n
}

// SetByHelper: only the helper realm, as the immediate caller.
func SetByHelper(cur realm, n int) {
	whogoes.MustBeRealm("gno.land/r/wgttest/helper", cur)
	byRealm = n
}

// SetDirect: only a user signing a MsgCall directly (no realm, no MsgRun).
func SetDirect(cur realm, n int) {
	lastUser = whogoes.MustBeDirectUser(0, cur)
	byUser = n
}

// SetByHopAddr: MustBeCaller with a realm's derived address as the wanted caller.
func SetByHopAddr(cur realm, n int) {
	whogoes.MustBeCaller(chain.PackageAddress("gno.land/r/wgttest/hop"), cur)
	byCaller = n
}

// SetEmptyRealm: MustBeRealm with an empty path is an input error.
func SetEmptyRealm(cur realm, n int) {
	whogoes.MustBeRealm("", cur)
	byRealm = n
}

// SetIfUser admits any user, including a MsgRun script's ephemeral realm:
// IsUser() is the check MustBeDirectUser replaces.
func SetIfUser(cur realm, n int) {
	if !cur.Previous().IsUser() {
		panic("users only")
	}
	byUser = n
}

// SetOriginAdmin trusts the transaction origin: the pattern the guards replace.
func SetOriginAdmin(cur realm, a address) {
	if unsafe.OriginCaller() != byOrigin {
		panic("unauthorized (origin)")
	}
	byOrigin = a
}

// CheckWith runs MustBeCaller against a realm value handed in by someone else.
func CheckWith(cur realm, other realm) {
	whogoes.MustBeCaller(owner, other)
	byCaller = -1
}

func State() string {
	return ufmt(byCaller) + " " + ufmt(byRealm) + " " + ufmt(byUser) + " " + string(byOrigin) + " " + string(lastUser)
}

func ufmt(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	s := ""
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	if neg {
		s = "-" + s
	}
	return s
}
