// Package helper is the one realm the guarded fixture trusts by path.
package helper

import (
	"gno.land/r/wgttest/guarded"
	"gno.land/r/wgttest/relay"
)

func Set(cur realm, n int)      { guarded.SetByHelper(cross(cur), n) }
func ViaRelay(cur realm, n int) { relay.Set(cross(cur), n) }
