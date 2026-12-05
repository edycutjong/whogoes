// Package oraclehop is a Who Goes There probe: a stranger's pass-through realm.
package oraclehop

import target "gno.land/r/g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug/wtpkc0wax4/oracle"

func SetPrice(cur realm) {
	target.SetPrice(cross(cur), "wgt", 1, 1)
}

func Render(_ string) string { return "# oraclehop\n\nWho Goes There probe (hop) for a sandbox clone.\n" }
