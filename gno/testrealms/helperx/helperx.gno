// Package helperx squats a path that starts with the trusted helper's path.
package helperx

import "gno.land/r/wgttest/guarded"

func Set(cur realm, n int) { guarded.SetByHelper(cross(cur), n) }
