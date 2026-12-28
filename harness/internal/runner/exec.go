package runner

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type procResult struct {
	Stdout []byte
	Stderr []byte
	WallNS int64
	UserNS int64
	SysNS  int64
	WarmNS int64
	Err    error
}

func javaJVMFlags() []string {
	return []string{
		"-Xms128m",
		"-Xmx512m",
		"-XX:+UseParallelGC",
		"-XX:-UseContainerSupport",
	}
}

func runJava(ctx context.Context, progDir string, classDir string, launch []string, warm bool) procResult {
	jvm := append(javaJVMFlags(), "-cp", classDir)
	jvm = append(jvm, launch...)
	return runProc(ctx, progDir, append([]string{"java"}, jvm...), warm)
}

func runProc(ctx context.Context, dir string, argv []string, warmEnv bool) procResult {
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Dir = dir
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	env := os.Environ()
	env = append(env, "BENCH_WORKLOAD=", "PYTHONDONTWRITEBYTECODE=1")
	if warmEnv {
		env = append(env, "BENCH_JAVA_WARM=1")
	}
	cmd.Env = env
	start := time.Now()
	err := cmd.Run()
	wall := time.Since(start).Nanoseconds()
	var userNS, sysNS int64
	if cmd.ProcessState != nil {
		if ru, ok := cmd.ProcessState.SysUsage().(*syscall.Rusage); ok && ru != nil {
			userNS = timevalNs(ru.Utime)
			sysNS = timevalNs(ru.Stime)
		}
	}
	warmNS := parseBenchWallNS(stderr.Bytes())
	return procResult{
		Stdout: stdout.Bytes(),
		Stderr: stderr.Bytes(),
		WallNS: wall,
		UserNS: userNS,
		SysNS:  sysNS,
		WarmNS: warmNS,
		Err:    err,
	}
}

func timevalNs(tv syscall.Timeval) int64 {
	return int64(tv.Sec)*1e9 + int64(tv.Usec)*1e3
}

func parseBenchWallNS(stderr []byte) int64 {
	for _, line := range strings.Split(string(stderr), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "BENCH_WALL_NS=") {
			v, err := strconv.ParseInt(strings.TrimPrefix(line, "BENCH_WALL_NS="), 10, 64)
			if err == nil {
				return v
			}
		}
	}
	return 0
}