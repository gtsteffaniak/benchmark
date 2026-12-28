package main

import (
	"fmt"
	"os"

	"github.com/alecthomas/kong"
	"github.com/gtsteffaniak/benchmark/harness/internal/hostwatchdog"
)

type CLI struct {
	LockPath string `help:"Host lock file path." default:"/run/lock/benchmarks/host.lock"`
	StaleSec int    `help:"Warn when a held lock exceeds this many seconds." default:"7200"`
	Ensure   bool   `help:"Create lock parent directory then exit 0."`
}

func main() {
	var cli CLI
	kong.Parse(&cli, kong.Name("bench-watchdog"), kong.UsageOnError())
	if cli.Ensure {
		if err := hostwatchdog.EnsureLockDir(cli.LockPath); err != nil {
			fmt.Fprintf(os.Stderr, "bench-watchdog: %v\n", err)
			os.Exit(1)
		}
		return
	}
	res, code := hostwatchdog.Inspect(hostwatchdog.Options{
		LockPath: cli.LockPath,
		StaleSec: cli.StaleSec,
		Log:      func(s string) { fmt.Println(s) },
	})
	if res.Message != "" && code == 0 {
		_ = res
	}
	os.Exit(code)
}