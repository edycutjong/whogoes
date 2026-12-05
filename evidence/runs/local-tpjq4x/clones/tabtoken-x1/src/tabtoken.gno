// Package tabtoken is a Who Goes There seeded sample: a bar-tab token.
// SetAdmin checks the transaction origin; Mint checks the immediate caller;
// Transfer debits whoever calls it and fails on an empty tab.
package tabtoken

import (
	"chain/runtime/unsafe"
	"strconv"
)

var (
	admin    = address("g1dq0tr32ck7cyxl73fyav9lh0reccj2nlypdjug")
	supply   int64
	holders  []address
	balances = map[address]int64{}
)

func init() { credit(admin, 1000) }

func credit(to address, n int64) {
	if _, ok := balances[to]; !ok {
		holders = append(holders, to)
	}
	balances[to] += n
}

// SetAdmin hands the token to a new admin.
func SetAdmin(cur realm, a address) {
	if unsafe.OriginCaller() != admin {
		panic("unauthorized (origin)")
	}
	admin = a
}

// Mint creates n new tokens for to.
func Mint(cur realm, to address, n int64) {
	if cur.Previous().Address() != admin {
		panic("unauthorized")
	}
	if n <= 0 {
		panic("invalid amount")
	}
	supply += n
	credit(to, n)
}

// Transfer moves n tokens from the caller to to.
func Transfer(cur realm, to address, n int64) {
	sender := cur.Previous().Address()
	if n <= 0 {
		panic("invalid amount")
	}
	if balances[sender] < n {
		panic("insufficient balance")
	}
	balances[sender] -= n
	credit(to, n)
}

func Admin() address            { return admin }
func TotalSupply() int64        { return supply }
func BalanceOf(a address) int64 { return balances[a] }

func Render(_ string) string {
	out := "# Tab token\n\nadmin: " + string(admin) + "\n\nminted: " + strconv.FormatInt(supply, 10) + "\n"
	for _, h := range holders {
		out += "\n- " + string(h) + ": " + strconv.FormatInt(balances[h], 10)
	}
	return out + "\n"
}
