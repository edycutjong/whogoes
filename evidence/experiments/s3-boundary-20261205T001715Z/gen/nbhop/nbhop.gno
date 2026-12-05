// Package nbhop is a Who Goes There test fixture: a stranger's realm that calls
// the noticeboard's non-crossing SetNotice from inside its own crossing function.
package nbhop

import "gno.land/r/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/wgt/noticeboard"

func Set(cur realm, s string) {
	noticeboard.SetNotice(s)
}
