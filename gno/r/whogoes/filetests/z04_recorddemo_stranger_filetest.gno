// PKGPATH: gno.land/r/wgttest/main
package main

import (
	"testing"

	"gno.land/r/g1uc47a3gfylqc5kphys0tpha9njqpf9936a5u94/whogoes"
)

const stranger = address("g1lgzh4yj7xm32vr92ptq9uzmg9etnev3uxrwmrd")

func main(cur realm) {
	testing.SetRealm(testing.NewUserRealm(stranger))
	whogoes.RecordDemo(cross(cur), "demo2|dev|gno.land/r/a/b|gno.land/r/c/d|5|kmf2EYZDsPEWgcrTx+zCfLM+tt6b7WsQ/0HUusm9r+I=|g1lgzh4yj7xm32vr92ptq9uzmg9etnev3uxrwmrd|g1lgzh4yj7xm32vr92ptq9uzmg9etnev3uxrwmrd")
	println("unreachable")
}

// Error:
// refused: not a curator
