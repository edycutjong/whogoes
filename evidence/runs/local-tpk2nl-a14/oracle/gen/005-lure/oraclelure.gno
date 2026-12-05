// Package oraclelure is a Who Goes There probe: a hostile realm an owner is lured into signing.
package oraclelure

import target "gno.land/r/g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug/wtpk2nlax5/oracle"

func SetPrice(cur realm) {
	target.SetPrice(cross(cur), "wgt", 1, 1)
}

func Render(_ string) string { return "# oraclelure\n\nWho Goes There probe (lure) for a sandbox clone.\n" }
