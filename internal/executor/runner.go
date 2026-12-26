package executor

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"

	"github.com/theDeemoonn/DevOrchestrator/internal/platform"
)

// CommandSpec describes a shell command to execute.
type CommandSpec struct {
	Command string
	Env     platform.Env
	OnLine  func(stream string, line string)
}

// Runner executes shell commands (or simulates them in dry-run mode).
type Runner interface {
	Run(ctx context.Context, spec CommandSpec) (string, error)
}

// SystemRunner executes real commands using sh (Unix) or PowerShell (Windows).
type SystemRunner struct{}

// Run executes spec.Command with an augmented PATH and synchronized pipe readers.
func (SystemRunner) Run(ctx context.Context, spec CommandSpec) (string, error) {
	var cmd *exec.Cmd
	if spec.Env.OS == platform.OSWindows {
		cmd = exec.CommandContext(ctx, "powershell", "-NoProfile", "-NonInteractive", "-Command", spec.Command)
	} else {
		cmd = exec.CommandContext(ctx, "sh", "-c", spec.Command)
	}

	envVars := os.Environ()
	currentPath := os.Getenv("PATH")
	augPath := platform.AugmentedPath(spec.Env, currentPath)
	if augPath != currentPath {
		updated := make([]string, 0, len(envVars)+1)
		replaced := false
		for _, kv := range envVars {
			if strings.HasPrefix(kv, "PATH=") {
				updated = append(updated, "PATH="+augPath)
				replaced = true
			} else {
				updated = append(updated, kv)
			}
		}
		if !replaced {
			updated = append(updated, "PATH="+augPath)
		}
		envVars = updated
	}
	cmd.Env = envVars

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", fmt.Errorf("stdout pipe: %w", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return "", fmt.Errorf("stderr pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("start command %q: %w", spec.Command, err)
	}

	var mu sync.Mutex
	var outBuf strings.Builder
	var wg sync.WaitGroup

	readStream := func(name string, r io.Reader) {
		defer wg.Done()
		scanner := bufio.NewScanner(r)
		// Increase max token size for verbose package manager lines.
		scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
		for scanner.Scan() {
			line := scanner.Text()
			mu.Lock()
			outBuf.WriteString(line)
			outBuf.WriteByte('\n')
			mu.Unlock()
			if spec.OnLine != nil {
				spec.OnLine(name, line)
			}
		}
	}

	wg.Add(2)
	go readStream("stdout", stdout)
	go readStream("stderr", stderr)

	// Always drain pipes completely before Wait to avoid races and deadlocks.
	wg.Wait()
	waitErr := cmd.Wait()
	if waitErr != nil {
		return outBuf.String(), fmt.Errorf("command %q failed: %w", spec.Command, waitErr)
	}
	return outBuf.String(), nil
}

// DryRunRunner records commands without executing them.
type DryRunRunner struct {
	mu       sync.Mutex
	Commands []string
}

// Run records the command and returns nil.
func (d *DryRunRunner) Run(_ context.Context, spec CommandSpec) (string, error) {
	d.mu.Lock()
	d.Commands = append(d.Commands, spec.Command)
	d.mu.Unlock()
	return "", nil
}

// Recorded returns a snapshot copy of recorded commands.
func (d *DryRunRunner) Recorded() []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := make([]string, len(d.Commands))
	copy(out, d.Commands)
	return out
}
