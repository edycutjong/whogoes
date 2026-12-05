// Package whogoeslure is a Who Goes There probe: a hostile realm an owner is lured into signing.
package whogoeslure

import target "gno.land/r/g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug/wtpkc0wsx6/whogoes"

func AddCurator(cur realm) {
	target.AddCurator(cross(cur), address("g1afhxh8kh6yh99gs6nagwk20xqr990yxmhtstys"))
}

func Render(_ string) string { return "# whogoeslure\n\nWho Goes There probe (lure) for a sandbox clone.\n" }
