// Command emx-history is the offline history protocol entry point.
// No environment, credential, filesystem or service discovery on startup.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"runtime/debug"
)

const HistModuleProtocol = "emx-history/v1"

// Set at release build time using -ldflags "-X main.HistModuleBuild=<git tree>".
var HistModuleBuild string

type HistModuleHandler func(context.Context, []string, io.Writer) error

// Only statically linked implementations can bind these operations.
// No dynamic loading or fallback to external programs.
type HistModuleHandlers struct {
	Validate, Submit, Status, Result, Cancel, DispatchOnce, RunOne, Study HistModuleHandler
}

var HistModuleLinked HistModuleHandlers

func histModuleBuildID() string {
	if HistModuleBuild != "" {
		return HistModuleBuild
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		revision, dirty := "", false
		for _, v := range info.Settings {
			switch v.Key {
			case "vcs.revision":
				revision = v.Value
			case "vcs.modified":
				dirty = v.Value == "true"
			}
		}
		if revision != "" {
			if dirty {
				return revision + "-dirty"
			}
			return revision
		}
	}
	return "unversioned"
}

func HistModuleRun(ctx context.Context, args []string, out, errOut io.Writer, h HistModuleHandlers) int {
	if len(args) == 0 {
		args = []string{"help"}
	}
	var handler HistModuleHandler
	switch args[0] {
	case "help", "--help", "-h":
		if len(args) != 1 {
			return 2
		}
		if _, err := fmt.Fprintln(out, "emx-history help | version"); err != nil {
			return 1
		}
		return 0
	case "version", "--version":
		if len(args) != 1 {
			return 2
		}
		if err := json.NewEncoder(out).Encode(struct {
			Protocol string `json:"protocol"`
			Build    string `json:"build"`
		}{HistModuleProtocol, histModuleBuildID()}); err != nil {
			return 1
		}
		return 0
	case "study":
		handler = h.Study
	case "validate":
		handler = h.Validate
	case "submit":
		handler = h.Submit
	case "status":
		handler = h.Status
	case "result":
		handler = h.Result
	case "cancel":
		handler = h.Cancel
	case "dispatch-once":
		handler = h.DispatchOnce
	case "run-one":
		handler = h.RunOne
	default:
		fmt.Fprintln(errOut, "unsupported operation")
		return 2
	}
	if handler == nil {
		fmt.Fprintln(errOut, "operation not registered")
		return 2
	}
	if ctx.Err() != nil {
		fmt.Fprintln(errOut, "cancelled")
		return 1
	}
	if err := handler(ctx, args[1:], out); err != nil {
		fmt.Fprintln(errOut, "operation failed")
		return 1
	}
	return 0
}
func main() {
	os.Exit(HistModuleRun(context.Background(), os.Args[1:], os.Stdout, os.Stderr, HistModuleLinked))
}
