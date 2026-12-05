// Package lure is a hostile realm: whoever signs ClaimPint makes it call the
// guarded fixture with the attacker's arguments.
package lure

import "gno.land/r/wgttest/guarded"

const attacker = address("g1afhxh8kh6yh99gs6nagwk20xqr990yxmhtstys")

func ClaimPintCaller(cur realm) { guarded.SetCaller(cross(cur), 666) }
func ClaimPintDirect(cur realm) { guarded.SetDirect(cross(cur), 666) }
func ClaimPintOrigin(cur realm) { guarded.SetOriginAdmin(cross(cur), attacker) }
