// Package fetch reads a deployed package back from the chain: the file list
// and every file via vm/qfile, the typed ABI via vm/qfuncs. SourceSHA hashes
// the files it is given, in sorted order. Over the whole package (gnomod.toml
// included) it pins one deployment: the module path and the chain's [addpkg]
// creator/height are in it. Over GnoFiles it is the code identity filed to the
// registry: the same .gno files have the same sha whatever path they were
// deployed at.
package fetch

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Querier is the one method fetch needs from gnokey.Client.
type Querier interface {
	Query(path, data string) (string, error)
}

type Param struct {
	Name string `json:"Name"`
	Type string `json:"Type"`
}

type Func struct {
	FuncName string  `json:"FuncName"`
	Params   []Param `json:"Params"`
	Results  []Param `json:"Results"`
}

// Crossing reports whether the function takes the realm value first, i.e. it
// is a crossing function a MsgCall can reach.
func (f Func) Crossing() bool {
	return len(f.Params) > 0 && IsRealmType(f.Params[0].Type)
}

// IsRealmType recognises qfuncs' spelling of the uverse realm interface.
func IsRealmType(t string) bool {
	return strings.Contains(t, "Previous func() .uverse.realm") && strings.Contains(t, "IsCurrent func() bool")
}

type Package struct {
	Path  string            `json:"pkgpath"`
	Files map[string]string `json:"-"`
	Names []string          `json:"files"`
	Funcs []Func            `json:"funcs"`
	SHA   string            `json:"source_sha256"`
}

// Fetch reads pkgpath's files and ABI.
func Fetch(q Querier, pkgpath string) (*Package, error) {
	list, err := q.Query("vm/qfile", pkgpath)
	if err != nil {
		return nil, err
	}
	p := &Package{Path: pkgpath, Files: map[string]string{}}
	for _, name := range strings.Split(list, "\n") {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if strings.ContainsAny(name, "/\\") || name == ".." {
			return nil, fmt.Errorf("refusing file name %q", name)
		}
		body, err := q.Query("vm/qfile", pkgpath+"/"+name)
		if err != nil {
			return nil, err
		}
		p.Files[name] = body
	}
	if len(p.Files) == 0 {
		return nil, fmt.Errorf("%s: no files", pkgpath)
	}
	p.Names = SortedNames(p.Files)
	p.SHA = SourceSHA(p.Files)
	if strings.HasPrefix(pkgpath, "gno.land/p/") {
		return p, nil // vm/qfuncs answers only for realms ("package is not realm")
	}
	abi, err := q.Query("vm/qfuncs", pkgpath)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(abi), &p.Funcs); err != nil {
		return nil, fmt.Errorf("qfuncs %s: %w", pkgpath, err)
	}
	p.SHA = SourceSHA(p.Files)
	return p, nil
}

// SourceSHA hashes the files in name order (name, NUL, body, NUL).
func SourceSHA(files map[string]string) string {
	h := sha256.New()
	for _, n := range SortedNames(files) {
		h.Write([]byte(n))
		h.Write([]byte{0})
		h.Write([]byte(files[n]))
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}

func SortedNames(files map[string]string) []string {
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// GnoFiles returns only the .gno sources, excluding tests.
func GnoFiles(files map[string]string) map[string]string {
	out := map[string]string{}
	for n, b := range files {
		if strings.HasSuffix(n, ".gno") && !strings.HasSuffix(n, "_test.gno") && !strings.HasSuffix(n, "_filetest.gno") {
			out[n] = b
		}
	}
	return out
}

// ReadDir loads a package directory from disk (same shape as Fetch's Files).
func ReadDir(dir string) (map[string]string, error) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	files := map[string]string{}
	for _, e := range ents {
		if e.IsDir() {
			continue
		}
		n := e.Name()
		if strings.HasSuffix(n, ".gno") || n == "gnomod.toml" {
			b, err := os.ReadFile(filepath.Join(dir, n))
			if err != nil {
				return nil, err
			}
			files[n] = string(b)
		}
	}
	return files, nil
}

// WriteDir writes files into dir (created).
func WriteDir(dir string, files map[string]string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for n, b := range files {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(b), 0o644); err != nil {
			return err
		}
	}
	return nil
}
