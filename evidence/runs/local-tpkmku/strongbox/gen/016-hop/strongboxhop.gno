// Package strongboxhop is a Who Goes There probe: a stranger's pass-through realm.
package strongboxhop

import target "gno.land/r/g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug/wtpkmkux16/strongbox"

func SetMotto(cur realm) {
	target.SetMotto(cross(cur), "wgt")
}

func Render(_ string) string { return "# strongboxhop\n\nWho Goes There probe (hop) for a sandbox clone.\n" }
