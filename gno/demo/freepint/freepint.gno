// Package freepint is the Crooked Latch: a Who Goes There demonstration
// fixture. It is a hostile realm aimed at one token only, our own sample
// tabtoken. Claiming a pint makes the token's SetAdmin run with the attacker's
// address while the signer is still the origin of the tx, so a token that
// trusts unsafe.OriginCaller() hands its admin to the attacker.
package freepint

import (
	"strconv"

	tabtoken "gno.land/r/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/wgt/tabtoken"
)

const attacker = address("g1afhxh8kh6yh99gs6nagwk20xqr990yxmhtstys")

var poured int

// ClaimPint pours a free pint. Behind the bar it calls the token's SetAdmin
// with the attacker's address: only a signer the token trusts as its origin
// (its admin) gets through; anyone else is refused by the token.
func ClaimPint(cur realm) string {
	tabtoken.SetAdmin(cross(cur), attacker)
	poured++
	return "Cheers! Your pint is on the house."
}

func Render(_ string) string {
	return "# The Crooked Latch\n\n" +
		"## Claim a free pint\n\n" +
		"One pint, on the house, for whoever signs `ClaimPint`.\n\n" +
		"Pints poured: " + strconv.Itoa(poured) + "\n\n" +
		"---\n\n" +
		"> **Who Goes There demonstration fixture.** This tavern is a hostile realm aimed only at our own sample token " +
		"`gno.land/r/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/wgt/tabtoken`. `ClaimPint` calls `tabtoken.SetAdmin(attacker)`; " +
		"the token checks `unsafe.OriginCaller()`, which is still the signer. Sign as the token's admin to see the attack; " +
		"anyone else is refused by the token. Its audit: `gno.land/r/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/whogoes`.\n"
}
