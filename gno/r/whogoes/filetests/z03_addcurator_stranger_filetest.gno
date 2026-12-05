// PKGPATH: gno.land/r/wgttest/main
package main

import (
	"testing"

	"gno.land/r/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/whogoes"
)

const stranger = address("g1lgzh4yj7xm32vr92ptq9uzmg9etnev3uxrwmrd")

// The registry dogfoods p/whogoes: AddCurator is guarded by MustBeCaller.
func main(cur realm) {
	testing.SetRealm(testing.NewUserRealm(stranger))
	whogoes.AddCurator(cross(cur), stranger)
	println("unreachable")
}

// Error:
// whogoes: refused: not the caller
