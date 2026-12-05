// Package taproomlure is a Who Goes There probe: a hostile realm an owner is lured into signing.
package taproomlure

import target "gno.land/r/g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug/wtpkazdx18/taproom"

func SetPrice(cur realm) {
	target.SetPrice(cross(cur), 1)
}

func Render(_ string) string { return "# taproomlure\n\nWho Goes There probe (lure) for a sandbox clone.\n" }
