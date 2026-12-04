// Package hop is a P0a precheck fixture: an innocent pass-through realm.
package hop

import target "gno.land/r/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/wgtpre/target"

func Whoami(cur realm) string { return target.Whoami(cross(cur)) }

func SetAdminOrigin(cur realm, a address) { target.SetAdminOrigin(cross(cur), a) }

func SetAdminPrev(cur realm, a address) { target.SetAdminPrev(cross(cur), a) }

func Render(path string) string { return "# hop\n\npass-through realm" }
