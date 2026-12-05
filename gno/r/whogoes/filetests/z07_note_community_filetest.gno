// PKGPATH: gno.land/r/wgttest/main
package main

import (
	"testing"

	"gno.land/r/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/whogoes"
)

const stranger = address("g1lgzh4yj7xm32vr92ptq9uzmg9etnev3uxrwmrd")

const payload = `wgt1|gno.land/r/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/wgt/noticeboard|seeded|98b6ec55edb3c963451f1c75d4587528fcf6d7d0ad1687c0edb5a5d95ff6dbb5|dev|296f29ac3a70e2110bdc84c0975aa43625b31132|tpjurk
C|gno.land/r/g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug/wtpjurkx1/noticeboard
C|gno.land/r/g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug/wtpjurkx2/noticeboard
C|gno.land/r/g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug/wtpjurkx3/noticeboard
C|gno.land/r/g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug/wtpjurkx4/noticeboard
C|gno.land/r/g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug/wtpjurkx5/noticeboard
C|gno.land/r/g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug/wtpjurkx6/noticeboard
W|Z25vbW9kLnRvbWw6MSBtb2R1bGUgcGF0aCDihpIgdGhlIHNhbmRib3ggY2xvbmUgcGF0aA==
W|Z25vbW9kLnRvbWw6NCBjaGFpbi1hZGRlZCBbYWRkcGtnXSB0YWJsZSBzdHJpcHBlZA==
R|Post|UG9zdChjdXIgcmVhbG0sIHMgc3RyaW5nKQ==
X|P5|ok|||dev|x+2lPqZjJQs+beetJ2LLyrfPpwveo7TRUR6Nr5DrjTs=,PE1IXJ94T5tllc5IH8Tajb5zgav4IKXpdfRN7co6/ZI=|gno.land/r/g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug/wtpjurkx1/noticeboard,gno.land/r/g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug/wtpjurkx2/noticeboard||
X|P1|open|||dev|Auzq8BVyWIIKKwadEmsmn96OPNqnGuh1h1+/5OR71aw=|gno.land/r/g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug/wtpjurkx3/noticeboard||b3BlbiB0byBhbnlvbmUg4oCUIGludGVuZGVkPyBpZiBub3Q6IHdob2dvZXMuTXVzdEJlQ2FsbGVyKGFkbWluLCBjdXIp
X|P3|skip|||||||
X|P4|skip|||||||
X|P2|skip|||||||
E|KyByZW5kZXI6IC0gd2d0
R|SetNotice|U2V0Tm90aWNlKOKApik=
X|P5|n/a|dXNlcnMgY2Fubm90IE1zZ0NhbGwgYSBub24tY3Jvc3NpbmcgZnVuY3Rpb24=||||||
X|P1|n/a|dXNlcnMgY2Fubm90IE1zZ0NhbGwgYSBub24tY3Jvc3NpbmcgZnVuY3Rpb24=||dev|G6QrwSj2kVQIRE7jb2I4PV1UL455TzPbRI8ezuirD0M=|gno.land/r/g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug/wtpjurkx4/noticeboard||
X|P3|open-realm|||dev|DbjPpN77jWOu6y1PlA8m6jwVQdiqZJhYGwmNbSoUDmI=|gno.land/r/g1865ulg2wrnur2t3cegwmprawwup87cxq3yzs40/wtpjurkx5/noticeboardhop||bWFrZSBpdCBjcm9zc2luZyBhbmQgZ3VhcmQgaXQg4oCUIGZ1bmMgRihjdXIgcmVhbG0sIOKApikgeyB3aG9nb2VzLk11c3RCZUNhbGxlcihhZG1pbiwgY3VyKTsg4oCmIH0g4oCUIG9yIHVuZXhwb3J0IGl0
X|P4|skip|||||||
X|P2|skip|||||||
N|Post|b3BlbiBieSBkZXNpZ24=
`

// Notes on open rows are curator-only.
func main(cur realm) {
	testing.SetRealm(testing.NewUserRealm(stranger))
	whogoes.FileAudit(cross(cur), payload)
	println("unreachable")
}

// Error:
// payload: N lines (open-row notes) are curator-only
