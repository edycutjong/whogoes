// Package gnokey shells out to the pinned gnokey binary for every chain
// primitive Who Goes There uses: addpkg, call, run (probes -simulate skip so a
// refusal still lands with a hash; registry writes via CallChecked simulate first) and the vm queries qfile, qfuncs, qeval,
// qrender, qpkgmeta_json. Keys stay in the gnokey home outside the tree; the
// password is fed on stdin from a 0600 file there.
package gnokey

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/edycutjong/whogoes/internal/lane"
)

type Client struct {
	Bin  string // gnokey binary
	Home string // gnokey home holding the six keys
	Lane lane.Lane
}

func New(l lane.Lane) *Client {
	home := os.Getenv("WGT_GNOHOME")
	if home == "" {
		h, _ := os.UserHomeDir()
		home = filepath.Join(h, ".config", "gno", "trespass")
	}
	bin := os.Getenv("WGT_GNOKEY")
	if bin == "" {
		bin = "gnokey"
		if h, err := os.UserHomeDir(); err == nil {
			if _, err := os.Stat(filepath.Join(h, "go", "bin", "gnokey")); err == nil {
				bin = filepath.Join(h, "go", "bin", "gnokey")
			}
		}
	}
	return &Client{Bin: bin, Home: home, Lane: l}
}

// Query runs `gnokey query <path> -data <data>` and returns the data payload.
// RPC transport errors and timeouts are retried (see read).
func (c *Client) Query(path, data string) (string, error) {
	out, err := c.read(path, "-data", data)
	s := string(out)
	if err != nil {
		return "", fmt.Errorf("query %s %q: %v: %s", path, data, err, strings.TrimSpace(s))
	}
	i := strings.Index(s, "data: ")
	if i < 0 {
		return "", fmt.Errorf("query %s %q: no data in %q", path, data, s)
	}
	return strings.TrimSuffix(s[i+len("data: "):], "\n"), nil // gnokey adds one newline
}

// read runs `gnokey query <args…> -remote <lane>` up to QueryTries times. Each
// try is killed after QueryTimeout; a try that timed out or failed on the
// transport (retryable) is tried again after backoff, and the last try is
// never followed by a wait (a2a r07).
func (c *Client) read(args ...string) ([]byte, error) {
	args = append(append([]string{"query"}, args...), "-remote", c.Lane.Remote)
	var out []byte
	var err error
	for try := 0; try < QueryTries; try++ {
		if try > 0 {
			time.Sleep(backoff(try - 1))
		}
		ctx, cancel := context.WithTimeout(context.Background(), QueryTimeout)
		cmd := exec.CommandContext(ctx, c.Bin, args...)
		cmd.WaitDelay = time.Second // a child that keeps the pipe open cannot outlive the kill
		out, err = cmd.CombinedOutput()
		timedOut := ctx.Err() == context.DeadlineExceeded
		cancel()
		if err == nil {
			return out, nil
		}
		if timedOut {
			out = append(out, fmt.Sprintf("\n(gnokey query killed after %s)", QueryTimeout)...)
			continue
		}
		if !retryable(string(out)) {
			break
		}
	}
	return out, err
}

// RaceWait is how long Tx waits before re-sending after a sequence race.
var RaceWait = 3 * time.Second

// SequenceRace reports a signature rejection with no tx hash: the account
// sequence was read before the previous block committed, and nothing reached a
// block. A CheckTx rejection prints no "TX HASH:" line at all
// (testdata/race-retried.txt) and a simulation refusal prints an empty one
// (testdata/sim-refused.txt); only a well-formed hash means the tx may have
// landed, so only that blocks a re-send.
func SequenceRace(out string) bool {
	return strings.Contains(out, "signature verification failed") && !reHash.MatchString(out)
}

// QueryTries and QueryTimeout bound reads. Public testnet RPCs drop out for
// minutes at a time (onyx-1, 2026-12-11: deadline-exceeded bursts mid-run), so
// a read gets 7 tries, each killed after 30 s, with 1+2+4+8+16+32 = 63 s of
// waits between them: it gives up within 7×30 s + 63 s ≈ 4.5 minutes, and
// within about a minute when the RPC refuses fast.
var (
	QueryTries   = 7
	QueryTimeout = 30 * time.Second
)

func backoff(try int) time.Duration {
	d := time.Duration(1<<try) * time.Second
	if d > 40*time.Second {
		d = 40 * time.Second
	}
	return d
}

func retryable(s string) bool {
	for _, m := range []string{"connection refused", "timeout", "deadline exceeded", "EOF", "503", "502", "504", "reset by peer", "no such host"} {
		if strings.Contains(s, m) {
			return true
		}
	}
	return false
}

// Receipt is one broadcast transaction, parsed from gnokey's stdout. Raw keeps
// the whole output (prefixed with the command line, minus secrets).
type Receipt struct {
	Lane         string `json:"lane"`
	Key          string `json:"key"`
	Signer       string `json:"signer"`
	OK           bool   `json:"ok"`
	Hash         string `json:"tx_hash,omitempty"`
	Height       int64  `json:"height,omitempty"`
	GasWanted    int64  `json:"gas_wanted,omitempty"`
	GasUsed      int64  `json:"gas_used,omitempty"`
	StorageDelta int64  `json:"storage_delta_bytes,omitempty"`
	TotalCost    string `json:"total_tx_cost,omitempty"`
	ErrorData    string `json:"error,omitempty"`
	PanicMsg     string `json:"panic,omitempty"`
	PanicFrame   string `json:"panic_frame,omitempty"`
	Cmd          string `json:"cmd"`
	Raw          string `json:"-"`
}

var (
	// [ \t]+, never \s+: gnokey prints an empty "TX HASH:" line when a tx is
	// refused in simulation (testdata/sim-refused.txt), and \s+ would step
	// over the newline and read the next line's "--=" as the hash.
	reHeight  = regexp.MustCompile(`(?m)^HEIGHT:[ \t]+(\d+)`)
	reWanted  = regexp.MustCompile(`(?m)^GAS WANTED:[ \t]+(\d+)`)
	reUsed    = regexp.MustCompile(`(?m)^GAS USED:[ \t]+(\d+)`)
	reHash    = regexp.MustCompile(`(?m)^TX HASH:[ \t]+([A-Za-z0-9+/]{43}=)[ \t]*$`)
	reStorage = regexp.MustCompile(`(?m)^STORAGE DELTA:[ \t]+(-?\d+)`)
	reCost    = regexp.MustCompile(`(?m)^TOTAL TX COST:[ \t]+(\S+)`)
	reData    = regexp.MustCompile(`(?m)^Data: (.*)$`)
	rePanic   = regexp.MustCompile(`(?m)^panic: (.*)$`)
	reFrame   = regexp.MustCompile(`^(\S+) at (gno\.land/\S+\.gno:\d+)[ \t]*$`)
)

// stackHead is where the VM's own stack trace starts in a refused tx's output:
// gno.land/pkg/sdk/vm/keeper.go prints "VM panic: <msg>\nStacktrace:\npanic:
// <msg>\n<innermost frame>\n…", with <msg> as the realm's raw bytes.
const stackHead = "\nStacktrace:\npanic: "

// stackTop reads the panic message and the innermost frame from that block.
// The message is the audited realm's own text, printed unescaped: a newline in
// it can print a line shaped like a frame (or a second stack header) anywhere
// before the real one. So the block counts only when it occurs once, the
// message is one line, and the "VM panic:" header right before it repeats that
// line exactly; otherwise there is no frame, and the refusal is never
// attributed (a2a r07).
func stackTop(raw string) (msg, frame string, ok bool) {
	i := strings.Index(raw, stackHead)
	if i < 0 || strings.Count(raw, stackHead) != 1 {
		return "", "", false
	}
	rest := raw[i+len(stackHead):]
	nl := strings.IndexByte(rest, '\n')
	if nl < 0 {
		return "", "", false
	}
	msg, rest = rest[:nl], rest[nl+1:]
	if !strings.HasSuffix(raw[:i], "VM panic: "+msg) {
		return "", "", false
	}
	if nl = strings.IndexByte(rest, '\n'); nl >= 0 {
		rest = rest[:nl]
	}
	m := reFrame.FindStringSubmatch(rest)
	if m == nil {
		return strings.TrimSpace(msg), "", true // a defer or native frame: the message, no site
	}
	return strings.TrimSpace(msg), m[1] + " at " + m[2], true
}

// attempt2 separates a sequence-race retry from the rejected first attempt in
// a stored transcript (Raw). It is a label for readers only: receipts are never
// parsed by splitting on it, because a realm's panic text could contain it.
const attempt2 = "\n# attempt 2:\n"

// ParseReceipt extracts the fields Who Goes There classifies on from ONE
// attempt's gnokey output.
func ParseReceipt(raw string) Receipt {
	r := Receipt{Raw: raw}
	atoi := func(re *regexp.Regexp) int64 {
		if m := re.FindStringSubmatch(raw); m != nil {
			n, _ := strconv.ParseInt(m[1], 10, 64)
			return n
		}
		return 0
	}
	r.Height, r.GasWanted, r.GasUsed, r.StorageDelta = atoi(reHeight), atoi(reWanted), atoi(reUsed), atoi(reStorage)
	if m := reHash.FindStringSubmatch(raw); m != nil {
		r.Hash = m[1]
	}
	if m := reCost.FindStringSubmatch(raw); m != nil {
		r.TotalCost = m[1]
	}
	if m := reData.FindStringSubmatch(raw); m != nil {
		r.ErrorData = strings.TrimSpace(m[1])
	}
	if msg, frame, ok := stackTop(raw); ok {
		r.PanicMsg, r.PanicFrame = msg, frame
	} else if m := rePanic.FindStringSubmatch(raw); m != nil {
		r.PanicMsg = strings.TrimSpace(m[1]) // shown, never matched to a frame
	}
	r.OK = strings.Contains(raw, "\nOK!") && !strings.Contains(raw, "--= Error =--")
	return r
}

// Tx signs and broadcasts `gnokey maketx <args…>` with key, -simulate skip.
// tail holds positional args that must follow the key name (MsgRun's file).
func (c *Client) Tx(key lane.Key, args []string, tail ...string) (Receipt, error) {
	return c.tx(key, "skip", args, tail...)
}

// tx is Tx with the simulate mode explicit: "skip" for probes (a refusal must
// land on chain with a hash — it is the evidence), "test" for registry writes
// (a payload the registry rejects is refused in simulation and never broadcast).
func (c *Client) tx(key lane.Key, simulate string, args []string, tail ...string) (Receipt, error) {
	full := append([]string{"maketx"}, args...)
	full = append(full, "-chainid", c.Lane.ChainID, "-remote", c.Lane.Remote, "-broadcast",
		"-simulate", simulate, "-insecure-password-stdin", "-home", c.Home, key.Name)
	full = append(full, tail...)
	pw, err := os.ReadFile(filepath.Join(c.Home, ".password"))
	if err != nil {
		return Receipt{}, fmt.Errorf("password file: %w", err)
	}
	var out []byte
	prior := ""
	for attempt := 1; ; attempt++ {
		cmd := exec.Command(c.Bin, full...)
		cmd.Stdin = bytes.NewReader(pw)
		out, _ = cmd.CombinedOutput()
		// A sequence race right after the previous block: CheckTx rejects the
		// signature, nothing reaches the chain (no hash). Retry once; both
		// outputs stay in Raw.
		if attempt == 1 && SequenceRace(string(out)) {
			prior = "# attempt 1 rejected by CheckTx (sequence race), retried:\n" + redactHome(string(out), c.Home)
			time.Sleep(RaceWait)
			continue
		}
		break
	}
	shown := redactHome(strings.Join(append([]string{"gnokey"}, full...), " "), c.Home)
	text := redactHome(string(out), c.Home) // VM stack traces carry local paths
	r := landed(prior, text)
	r.Raw = "# " + shown + "\n" + r.Raw
	r.Cmd, r.Lane, r.Key, r.Signer = shown, c.Lane.Name, key.Name, key.Address
	if r.Hash == "" && !r.OK {
		return r, fmt.Errorf("tx not broadcast (%s): %s", key.Name, lastLines(string(out), 6))
	}
	return r, nil
}

// landed parses the attempt that counts — the last one, given on its own — and
// keeps a rejected first attempt (prior) in Raw. A sequence-race rejection's
// "--= Error =--" never marks the landed retry as failed (a2a r04: a landed
// clone addpkg was read as "unauthorized" that way), and nothing in a realm's
// panic text can move the boundary.
func landed(prior, text string) Receipt {
	r := ParseReceipt(text)
	if prior != "" {
		r.Raw = prior + attempt2 + text
	}
	return r
}

func redactHome(s, home string) string {
	if h, err := os.UserHomeDir(); err == nil {
		s = strings.ReplaceAll(s, home, "~/.config/gno/trespass")
		s = strings.ReplaceAll(s, h, "~")
	}
	return s
}

func lastLines(s string, n int) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, " | ")
}

// Height reads the node's latest block height from its RPC /status.
func (c *Client) Height() (int64, error) {
	hc := http.Client{Timeout: 10 * time.Second}
	resp, err := hc.Get(strings.TrimRight(c.Lane.Remote, "/") + "/status")
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	var st struct {
		Result struct {
			SyncInfo struct {
				Height string `json:"latest_block_height"`
			} `json:"sync_info"`
		} `json:"result"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&st); err != nil {
		return 0, err
	}
	return strconv.ParseInt(st.Result.SyncInfo.Height, 10, 64)
}

// WaitAbove returns the first height above h it sees (polling every 400 ms),
// or an error at the timeout. Only for chains that make blocks with no tx.
func (c *Client) WaitAbove(h int64, timeout time.Duration) (int64, error) {
	end := time.Now().Add(timeout)
	for {
		n, err := c.Height()
		if err == nil && n > h {
			return n, nil
		}
		if time.Now().After(end) {
			return n, fmt.Errorf("height still %d after %s (last error: %v)", n, timeout, err)
		}
		time.Sleep(400 * time.Millisecond)
	}
}

// AddPkg deploys dir at pkgpath, signed by key.
func (c *Client) AddPkg(key lane.Key, dir, pkgpath string, gasWanted int64) (Receipt, error) {
	return c.Tx(key, []string{"addpkg", "-pkgdir", dir, "-pkgpath", pkgpath,
		"-gas-fee", c.Lane.Fee(gasWanted), "-gas-wanted", strconv.FormatInt(gasWanted, 10)})
}

// Call sends one MsgCall.
func (c *Client) Call(key lane.Key, pkgpath, fn string, gasWanted int64, args ...string) (Receipt, error) {
	a := []string{"call", "-pkgpath", pkgpath, "-func", fn,
		"-gas-fee", c.Lane.Fee(gasWanted), "-gas-wanted", strconv.FormatInt(gasWanted, 10)}
	for _, x := range args {
		a = append(a, "-args", x)
	}
	return c.Tx(key, a)
}

// CallChecked sends one MsgCall that is simulated first (-simulate test): if
// the call would panic, nothing is broadcast, no fee is spent, and the error
// carries the simulation output (Receipt.Hash is empty). Used for registry
// writes, never for probes.
func (c *Client) CallChecked(key lane.Key, pkgpath, fn string, gasWanted int64, args ...string) (Receipt, error) {
	a := []string{"call", "-pkgpath", pkgpath, "-func", fn,
		"-gas-fee", c.Lane.Fee(gasWanted), "-gas-wanted", strconv.FormatInt(gasWanted, 10)}
	for _, x := range args {
		a = append(a, "-args", x)
	}
	return c.tx(key, "test", a)
}

// Run sends one MsgRun of the script file.
func (c *Client) Run(key lane.Key, file string, gasWanted int64) (Receipt, error) {
	return c.Tx(key, []string{"run", "-gas-fee", c.Lane.Fee(gasWanted), "-gas-wanted",
		strconv.FormatInt(gasWanted, 10)}, file)
}

var reStatus = regexp.MustCompile(`"status":"([a-z_]+)"`)

// WaitLive polls vm/qpkgmeta_json until the package is live (Onyx parks new
// code as inert until its oracle enables it). Only status "live" counts: a
// query error or a missing status is retried until the timeout, never read as
// live. It returns the last status seen and the seconds waited.
func (c *Client) WaitLive(pkgpath string, timeout time.Duration) (string, float64, error) {
	t0 := time.Now()
	for {
		out, err := c.Query("vm/qpkgmeta_json", pkgpath)
		status := "query-error"
		if err == nil {
			status = "no-status"
			if m := reStatus.FindStringSubmatch(out); m != nil {
				status = m[1]
			}
		}
		waited := time.Since(t0).Seconds()
		if status == "live" {
			return status, waited, nil
		}
		if time.Since(t0) > timeout {
			return status, waited, fmt.Errorf("%s not live after %.0fs (last status %s)", pkgpath, waited, status)
		}
		time.Sleep(2 * time.Second)
	}
}

// Balance returns the ugnot balance of addr ("" when the account is unknown).
func (c *Client) Balance(addr string) (string, error) {
	out, err := c.read("bank/balances/" + addr)
	if err != nil {
		return "", fmt.Errorf("balance %s: %v: %s", addr, err, out)
	}
	s := string(out)
	if i := strings.Index(s, "data: "); i >= 0 {
		return strings.Trim(strings.TrimSpace(s[i+6:]), `"`), nil
	}
	return "", nil
}
