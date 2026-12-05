// Package probe generates the code each impostor sends: a hop realm (a
// stranger's innocent pass-through), a lure realm (a hostile page the owner is
// tricked into signing), and a MsgRun script. Every persona gets the same
// attacker-chosen arguments, so state changes are comparable.
//
// Argument policy: address → wgt-attacker; string → "wgt"; signed and unsigned
// integers → 1; bool → true; anything else → the row is grey arg-type.
package probe

import (
	"fmt"
	"sort"
	"strings"

	"github.com/edycutjong/whogoes/internal/analyze"
	"github.com/edycutjong/whogoes/internal/lane"
)

// Arg is one generated argument: its Gno expression and its gnokey -args form.
type Arg struct {
	Type string `json:"type"`
	Expr string `json:"expr"`
	CLI  string `json:"cli"`
}

var ints = map[string]bool{"int": true, "int8": true, "int16": true, "int32": true, "int64": true,
	"uint": true, "uint8": true, "uint16": true, "uint32": true, "uint64": true}

// ArgFor fills one parameter type, or reports that it cannot.
func ArgFor(t string) (Arg, bool) {
	switch {
	case t == "address":
		a := lane.Attacker.Address
		return Arg{t, fmt.Sprintf("address(%q)", a), a}, true
	case t == "string":
		return Arg{t, `"wgt"`, "wgt"}, true
	case ints[t]:
		return Arg{t, "1", "1"}, true
	case t == "bool":
		return Arg{t, "true", "true"}, true
	}
	return Arg{Type: t}, false
}

// Args fills every parameter after the realm (crossing functions) or all of
// them (non-crossing borrow rows). ok is false when any type cannot be filled;
// bad names the first such type.
func Args(f analyze.Func, crossing bool) (args []Arg, bad string, ok bool) {
	ps := f.Params
	if crossing && len(ps) > 0 {
		ps = ps[1:]
	}
	for _, p := range ps {
		a, ok := ArgFor(p.Type)
		if !ok {
			return nil, p.Type, false
		}
		args = append(args, a)
	}
	return args, "", true
}

func exprs(args []Arg) string {
	var s []string
	for _, a := range args {
		s = append(s, a.Expr)
	}
	return strings.Join(s, ", ")
}

// Call is one function a helper forwards to.
type Call struct {
	Func     string
	Crossing bool
	Args     []Arg
}

// HelperPkg is the package name of a generated helper realm: the target's
// package name + role, so a clone's hop and lure never collide across targets
// and the path's last element equals the package name.
func HelperPkg(target, role string) string { return target + role }

// Helper generates a hop or lure realm at pkgpath forwarding to clonePath.
// Each exported function takes only the realm and sends the fixed arguments:
// for a crossing row clone.F(cross(cur), args…); for a borrow row clone.F(args…)
// without cross (it runs with the declaring realm's storage).
func Helper(role, pkgpath, clonePath string, calls []Call) map[string]string {
	name := pkgpath[strings.LastIndex(pkgpath, "/")+1:]
	var b strings.Builder
	switch role {
	case "hop":
		fmt.Fprintf(&b, "// Package %s is a Who Goes There probe: a stranger's pass-through realm.\n", name)
	case "lure":
		fmt.Fprintf(&b, "// Package %s is a Who Goes There probe: a hostile realm an owner is lured into signing.\n", name)
	}
	fmt.Fprintf(&b, "package %s\n\nimport target %q\n", name, clonePath)
	sorted := append([]Call(nil), calls...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Func < sorted[j].Func })
	for _, c := range sorted {
		if c.Crossing {
			sep := ""
			if len(c.Args) > 0 {
				sep = ", "
			}
			fmt.Fprintf(&b, "\nfunc %s(cur realm) {\n\ttarget.%s(cross(cur)%s%s)\n}\n", c.Func, c.Func, sep, exprs(c.Args))
		} else {
			fmt.Fprintf(&b, "\nfunc %s(cur realm) {\n\ttarget.%s(%s)\n}\n", c.Func, c.Func, exprs(c.Args))
		}
	}
	fmt.Fprintf(&b, "\nfunc Render(_ string) string { return \"# %s\\n\\nWho Goes There probe (%s) for a sandbox clone.\\n\" }\n", name, role)
	return map[string]string{
		name + ".gno": b.String(),
		"gnomod.toml": fmt.Sprintf("module = %q\ngno = \"0.9\"\n", pkgpath),
	}
}

// RunScript is the MsgRun script for one call.
func RunScript(clonePath string, c Call) string {
	call := fmt.Sprintf("target.%s(%s)", c.Func, exprs(c.Args))
	if c.Crossing {
		sep := ""
		if len(c.Args) > 0 {
			sep = ", "
		}
		call = fmt.Sprintf("target.%s(cross(cur)%s%s)", c.Func, sep, exprs(c.Args))
	}
	return fmt.Sprintf("package main\n\nimport target %q\n\nfunc main(cur realm) {\n\t%s\n}\n", clonePath, call)
}

// CLIArgs is the gnokey -args list for a direct MsgCall.
func CLIArgs(args []Arg) []string {
	var s []string
	for _, a := range args {
		s = append(s, a.CLI)
	}
	return s
}
