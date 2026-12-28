package docker

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type Client struct {
	Binary string
}

func New() *Client {
	bin := "docker"
	if _, err := exec.LookPath(bin); err != nil {
		return &Client{Binary: ""}
	}
	return &Client{Binary: bin}
}

func (c *Client) Available() bool {
	return c.Binary != ""
}

type RunSpec struct {
	Image   string
	WorkDir string
	Mounts  []string
	Env     []string
	Cmd     []string
}

// RunArgs builds docker run argv for logging/doctor.
func (c *Client) RunArgs(spec RunSpec) []string {
	args := []string{"run", "--rm"}
	for _, m := range spec.Mounts {
		args = append(args, "-v", m)
	}
	for _, e := range spec.Env {
		args = append(args, "-e", e)
	}
	if spec.WorkDir != "" {
		args = append(args, "-w", spec.WorkDir)
	}
	args = append(args, spec.Image)
	args = append(args, spec.Cmd...)
	return args
}

// Run executes docker run or stubs when docker is unavailable.
func (c *Client) Run(ctx context.Context, spec RunSpec) error {
	if !c.Available() {
		return fmt.Errorf("docker unavailable: stub exec for image %s cmd=%s", spec.Image, strings.Join(spec.Cmd, " "))
	}
	cmd := exec.CommandContext(ctx, c.Binary, c.RunArgs(spec)...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func (c *Client) Pull(ctx context.Context, image string) error {
	if !c.Available() {
		return fmt.Errorf("docker unavailable: cannot pull %s", image)
	}
	cmd := exec.CommandContext(ctx, c.Binary, "pull", image)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}