// Package relay sits between the trusted helper and the guarded fixture.
package relay

import "gno.land/r/wgttest/guarded"

func Set(cur realm, n int) { guarded.SetByHelper(cross(cur), n) }
