// Package strongboxlure is a Who Goes There probe: a hostile realm an owner is lured into signing.
package strongboxlure

import target "gno.land/r/g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug/wtpjsa1x22/strongbox"

func SetMotto(cur realm) {
	target.SetMotto(cross(cur), "wgt")
}

func Render(_ string) string { return "# strongboxlure\n\nWho Goes There probe (lure) for a sandbox clone.\n" }
