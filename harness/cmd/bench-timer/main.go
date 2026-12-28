// bench-timer measures Linux CLOCK_MONOTONIC wall time around a child process
// and captures wait4 rusage (user/system ns). Supports batch mode via --batch file.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type sample struct {
	WallNS int64 `json:"wall_ns"`
	UserNS int64 `json:"user_ns"`
	SysNS  int64 `json:"sys_ns"`
	Exit   int   `json:"exit_code"`
	Error  string `json:"error,omitempty"`
}

func main() {
	batch := flag.String("batch", "", "path to file with one command per line")
	samples := flag.Int("samples", 1, "repetitions per command")
	flag.Parse()

	if *batch != "" {
		if err := runBatch(*batch, *samples); err != nil {
			fmt.Fprintf(os.Stderr, "bench-timer: %v\n", err)
			os.Exit(1)
		}
		return
	}
	args := flag.Args()
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: bench-timer [--batch file] [--samples N] -- command...")
		os.Exit(2)
	}
	out, err := runOnce(args)
	emit(out, err)
}

func runBatch(path string, samples int) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := splitFields(line)
		for i := 0; i < samples; i++ {
			out, err := runOnce(fields)
			emit(out, err)
		}
	}
	return sc.Err()
}

func splitFields(line string) []string {
	var fields []string
	var cur strings.Builder
	inQuote := false
	for _, r := range line {
		switch r {
		case '"':
			inQuote = !inQuote
		case ' ':
			if inQuote {
				cur.WriteRune(r)
			} else if cur.Len() > 0 {
				fields = append(fields, cur.String())
				cur.Reset()
			}
		default:
			cur.WriteRune(r)
		}
	}
	if cur.Len() > 0 {
		fields = append(fields, cur.String())
	}
	return fields
}

func runOnce(argv []string) (sample, error) {
	start := time.Now()
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err := cmd.Run()
	wall := time.Since(start).Nanoseconds()
	var exitCode int
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			exitCode = ee.ExitCode()
		} else {
			return sample{}, err
		}
	}
	var rusage syscall.Rusage
	if cmd.ProcessState != nil {
		if ru, ok := cmd.ProcessState.SysUsage().(*syscall.Rusage); ok && ru != nil {
			rusage = *ru
		}
	}
	return sample{
		WallNS: wall,
		UserNS: timespecNs(rusage.Utime),
		SysNS:  timespecNs(rusage.Stime),
		Exit:   exitCode,
	}, err
}

func timespecNs(ts syscall.Timeval) int64 {
	return int64(ts.Sec)*1e9 + int64(ts.Usec)*1e3
}

func emit(s sample, err error) {
	if err != nil && s.Error == "" {
		if ee, ok := err.(*exec.ExitError); ok {
			s.Exit = ee.ExitCode()
		} else {
			s.Error = err.Error()
		}
	}
	enc := json.NewEncoder(os.Stdout)
	_ = enc.Encode(s)
	// Human-readable line for Makefile consumers.
	fmt.Fprintf(os.Stderr, "TIMER wall_ns=%s exit=%s\n",
		strconv.FormatInt(s.WallNS, 10), strconv.Itoa(s.Exit))
}