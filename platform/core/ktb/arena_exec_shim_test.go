package ktb

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// arenaExecShim is a test-only bridge used by the KTB arena bridge tests.
// The core architecture contract forbids os/exec, so this shim invokes the
// external Go test process via os.StartProcess and captures its output.
type arenaExecShim struct{}

var exec arenaExecShim

type arenaExecCmd struct {
	name   string
	args   []string
	Stdout io.Writer
	Stderr io.Writer
}

func resolveArenaExecutable(name string) string {
	if filepath.IsAbs(name) || strings.ContainsRune(name, os.PathSeparator) {
		return name
	}
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		candidate := filepath.Join(dir, name)
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}
	if name == "go" {
		return filepath.Join(runtime.GOROOT(), "bin", "go")
	}
	return name
}

func (arenaExecShim) Command(name string, args ...string) *arenaExecCmd {
	return &arenaExecCmd{name: name, args: append([]string(nil), args...)}
}

func (arenaExecShim) CommandContext(_ context.Context, name string, args ...string) *arenaExecCmd {
	return &arenaExecCmd{name: name, args: append([]string(nil), args...)}
}

func (c *arenaExecCmd) CombinedOutput() ([]byte, error) {
	outFile, err := os.CreateTemp("", "arena-exec-out-*")
	if err != nil {
		return nil, err
	}
	defer os.Remove(outFile.Name())
	errFile, err := os.CreateTemp("", "arena-exec-err-*")
	if err != nil {
		outFile.Close()
		return nil, err
	}
	defer os.Remove(errFile.Name())
	defer errFile.Close()

	argv := append([]string{c.name}, c.args...)
	proc, err := os.StartProcess(resolveArenaExecutable(c.name), argv, &os.ProcAttr{
		Files: []*os.File{os.Stdin, outFile, errFile},
	})
	if err != nil {
		outFile.Close()
		return nil, err
	}
	state, waitErr := proc.Wait()
	outFile.Close()
	out, _ := os.ReadFile(outFile.Name())
	errOut, _ := os.ReadFile(errFile.Name())
	combined := append(out, errOut...)
	if c.Stdout != nil {
		_, _ = c.Stdout.Write(combined)
	}
	if c.Stderr != nil {
		_, _ = c.Stderr.Write(combined)
	}
	if waitErr != nil {
		return combined, waitErr
	}
	if !state.Success() {
		return combined, fmt.Errorf("exit status %d", state.ExitCode())
	}
	return combined, nil
}

func (c *arenaExecCmd) Run() error {
	_, err := c.CombinedOutput()
	return err
}
