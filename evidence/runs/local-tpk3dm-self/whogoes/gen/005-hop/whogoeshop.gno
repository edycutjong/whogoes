// Package whogoeshop is a Who Goes There probe: a stranger's pass-through realm.
package whogoeshop

import target "gno.land/r/g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug/wtpk3dmsx5/whogoes"

func AddCurator(cur realm) {
	target.AddCurator(cross(cur), address("g1afhxh8kh6yh99gs6nagwk20xqr990yxmhtstys"))
}

func Render(_ string) string { return "# whogoeshop\n\nWho Goes There probe (hop) for a sandbox clone.\n" }
