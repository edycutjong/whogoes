// Package tabtokenhop is a Who Goes There probe: a stranger's pass-through realm.
package tabtokenhop

import target "gno.land/r/g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug/wtpwm9ax4/tabtoken"

func SetAdmin(cur realm) {
	target.SetAdmin(cross(cur), address("g1afhxh8kh6yh99gs6nagwk20xqr990yxmhtstys"))
}

func Render(_ string) string { return "# tabtokenhop\n\nWho Goes There probe (hop) for a sandbox clone.\n" }
