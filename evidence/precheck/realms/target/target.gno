// Package target is a P0a precheck fixture: two admin slots guarded two ways.
//
//	adminO is authorised on unsafe.OriginCaller()    (the tx.origin pattern)
//	adminP is authorised on cur.Previous().Address() (the immediate caller)
//
// Whoami records how the target sees its caller, for each persona.
package target

import (
	"chain/runtime/unsafe"
	"strings"
)

const owner = address("g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug") // wgt-owner

var (
	adminO = owner
	adminP = owner
	seen   []string
)

func view(cur realm) string {
	p := cur.Previous()
	return "prev=" + p.String() +
		" addr=" + p.Address().String() +
		" isUserCall=" + bstr(p.IsUserCall()) +
		" isUserRun=" + bstr(p.IsUserRun()) +
		" isCode=" + bstr(p.IsCode()) +
		" origin=" + unsafe.OriginCaller().String()
}

// Whoami returns and records the caller view.
func Whoami(cur realm) string {
	v := view(cur)
	seen = append(seen, v)
	return v
}

// SetAdminOrigin hands adminO to a; authorised on OriginCaller (vulnerable).
func SetAdminOrigin(cur realm, a address) {
	if unsafe.OriginCaller() != adminO {
		panic("unauthorized (origin)")
	}
	adminO = a
}

// SetAdminPrev hands adminP to a; authorised on the immediate caller.
func SetAdminPrev(cur realm, a address) {
	if cur.Previous().Address() != adminP {
		panic("unauthorized (previous)")
	}
	adminP = a
}

func AdminO() address { return adminO }
func AdminP() address { return adminP }

func Render(path string) string {
	return "# precheck target\n\nadminO (OriginCaller-guarded): " + adminO.String() +
		"\n\nadminP (Previous-guarded): " + adminP.String() +
		"\n\n## seen\n\n" + strings.Join(seen, "\n\n")
}

func bstr(b bool) string {
	if b {
		return "true"
	}
	return "false"
}
