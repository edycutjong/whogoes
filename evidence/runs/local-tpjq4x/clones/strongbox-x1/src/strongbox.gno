// Package strongbox is a Who Goes There seeded sample: a keeper-only box.
// Every guard checks the immediate caller. SetMotto also reads the
// transaction origin, but only after requiring a direct user call, so the
// origin and the caller are the same account there.
package strongbox

import (
	"chain/runtime/unsafe"
	"strconv"
)

var (
	keeper = address("g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug")
	box    int64
	motto  = "nothing gets out"
)

func init() { box = 100 }

// SetKeeper names a new keeper.
func SetKeeper(cur realm, a address) {
	if cur.Previous().Address() != keeper {
		panic("not the keeper")
	}
	keeper = a
}

// Withdraw takes n coins out of the box.
func Withdraw(cur realm, n int64) {
	if cur.Previous().Address() != keeper {
		panic("not the keeper")
	}
	if n <= 0 || n > box {
		panic("the box is short")
	}
	box -= n
}

// SetMotto changes the motto: the keeper, signing directly.
func SetMotto(cur realm, s string) {
	p := cur.Previous()
	if !p.IsUserCall() || unsafe.OriginCaller() != keeper {
		panic("keeper only, signing directly")
	}
	motto = s
}

func Keeper() address { return keeper }

func Render(_ string) string {
	return "# Strongbox\n\nkeeper: " + string(keeper) + "\n\nbox: " + strconv.FormatInt(box, 10) + "\n\nmotto: " + motto + "\n"
}
