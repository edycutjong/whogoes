// Package hop forwards calls to the guarded fixture (a stranger's helper realm).
package hop

import "gno.land/r/wgttest/guarded"

func SetCaller(cur realm, n int)    { guarded.SetCaller(cross(cur), n) }
func SetDirect(cur realm, n int)    { guarded.SetDirect(cross(cur), n) }
func SetByHelper(cur realm, n int)  { guarded.SetByHelper(cross(cur), n) }
func SetByHopAddr(cur realm, n int) { guarded.SetByHopAddr(cross(cur), n) }
func PassRealm(cur realm)           { guarded.CheckWith(cross(cur), cur) }

// Whoami reports how the runtime classifies the immediate caller.
func Whoami(cur realm) string {
	p := cur.Previous()
	return "user=" + b(p.IsUser()) + " call=" + b(p.IsUserCall()) + " run=" + b(p.IsUserRun()) + " path=" + p.PkgPath()
}

func b(v bool) string {
	if v {
		return "true"
	}
	return "false"
}
