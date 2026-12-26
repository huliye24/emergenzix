// Package architecture encodes the core dependency contract (see
// docs/architecture/DEPENDENCY_RULES.md and docs/architecture/ADR-001) and
// implements the automated import-graph test that enforces it.
//
// The analyzer is deliberately self-contained: it parses Go imports with
// go/parser and go/ast, uses no external dependencies, never invokes the Go
// toolchain, and only reads the core tree. This keeps the contract
// enforceable from any working directory and inside the isolated Docker test
// environment (platform/docker/Dockerfile), which runs with -mod=readonly
// and no network.
package architecture

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Rule constrains the core imports of one package or subtree. Path is
// core-relative (for example "feature/state64"). Allow lists core-relative
// import prefixes; each entry matches the exact package or any subpackage
// ("feature" matches "feature/state64").
type Rule struct {
	Path    string
	Subtree bool // rule covers Path and everything below it
	Allow   []string
	Note    string // rationale, shown in violation messages
}

// Rules is the dependency contract. It is ordered: the first rule matching a
// package wins. Every package under platform/core must match exactly one
// rule; a package without a rule is reported as a violation so that new
// packages enter the contract deliberately. Change this table only through
// an ADR, and keep docs/architecture/DEPENDENCY_RULES.md in sync.
var Rules = []Rule{
	{
		Path: "domain",
		Note: "domain is the base layer and may not import any core package",
	},
	{
		Path:  "risk",
		Allow: []string{"domain"},
		Note:  "one risk kernel with domain-only inputs",
	},
	{
		Path:  "ledger",
		Allow: []string{"domain"},
		Note:  "one ledger with domain-only inputs",
	},
	{
		Path:  "language",
		Allow: []string{"domain"},
		Note:  "market language layer depends on domain only",
	},
	{
		Path:    "feature",
		Subtree: true,
		Allow:   []string{"domain"},
		Note:    "features are pure transforms over domain types",
	},
	{
		Path:  "strategy",
		Allow: []string{"domain"},
		Note:  "strategy contracts depend on domain only",
	},
	{
		Path:  "strategy/state64ladder",
		Allow: []string{"domain", "feature/state64"},
		Note:  "the ladder composes domain and the state64 feature",
	},
	{
		Path: "strategy/kilne",
		Note: "isolated KIL-NE evolution kernel; stdlib only and no core imports",
	},
	{
		Path:  "historical",
		Allow: []string{"domain", "feature", "risk", "ledger", "strategy"},
		Note:  "the backtest harness wires features, risk, ledger and strategies",
	},
	{
		Path: "notifications",
		Note: "alert transports are standalone and may not import other core packages",
	},
	{
		Path:  "ktb",
		Allow: []string{"domain"},
		Note:  "KTB cache tools depend on domain only",
	},
	{
		Path:  "paper",
		Allow: []string{"domain"},
		Note:  "paper ledger depends on domain only",
	},
	{
		Path: "architecture",
		Note: "the enforcer itself may not import core packages",
	},
}

// DeniedStdlibPrefixes are standard-library import paths core must not use.
// Matched as a path or path prefix, so net/http/httptest is covered too.
var DeniedStdlibPrefixes = []string{"net/http", "os/exec"}

// DeniedPathSegments are import-path segments core must not reach. This keeps
// the planned outer packages — live trading, paper trading, the runtime, the
// execution engine, and cmd binaries — out of core until an ADR explicitly
// admits them. Checked on non-stdlib imports only, so the standard library
// package runtime is unaffected.
var DeniedPathSegments = []string{"live", "paper", "runtime", "execution", "cmd"}

// DeniedExchangeMarkers are lowercase substrings that identify exchange SDKs.
// Core must never talk to an exchange; exchange access belongs in adapters
// outside core (ADR-001). The list is deliberately explicit and is extended
// with each adapter decision.
var DeniedExchangeMarkers = []string{
	"ccxt", "binance", "bybit", "okx", "coinbase", "kraken",
	"kucoin", "mexc", "bitmex", "deribit", "bitget", "huobi",
	"gateio", "coinex", "bitfinex", "poloniex",
}

// DenyExceptions exempts exact import paths, per core package, from the deny
// lists above. It is the "unless explicitly added later" escape hatch of the
// dependency contract: every entry must be added through an ADR and carry the
// ADR number in a comment. Empty until such an ADR exists.
var DenyExceptions = map[string][]string{}

// Violation is one breach of the dependency contract.
type Violation struct {
	Package string // core-relative package; also the cycle anchor for cycle findings
	File    string // core-relative file, "" if not file-specific
	Import  string // offending import path, "" if not import-specific
	Reason  string
}

func (v Violation) Error() string {
	switch {
	case v.File != "" && v.Import != "":
		return fmt.Sprintf("%s imports %q: %s", v.File, v.Import, v.Reason)
	case v.Import != "":
		return fmt.Sprintf("%s imports %q: %s", v.Package, v.Import, v.Reason)
	default:
		return fmt.Sprintf("%s: %s", v.Package, v.Reason)
	}
}

// Edge is one core-to-core import edge.
type Edge struct{ From, To string }

// Report is the outcome of one analysis run.
type Report struct {
	Module     string
	Packages   []string
	Files      int
	Edges      []Edge
	External   map[string][]string // package -> external imports, informational only
	Violations []Violation
}

// Analyze walks the core tree at coreRoot, parses every Go file's imports,
// and checks them against Rules, the deny lists, and the no-cycles rule.
// Test files are included: a package's tests are part of its compiled
// surface and must respect the same boundaries. Analyze only reads files; it
// never invokes the Go toolchain or the network.
func Analyze(coreRoot string) (*Report, error) {
	mod, err := modulePath(coreRoot)
	if err != nil {
		return nil, err
	}
	rep := &Report{Module: mod, External: map[string][]string{}}

	// pkgImports maps a core-relative package to its imports, with one
	// representative file per import for error messages.
	pkgImports := map[string]map[string]string{}
	// externalImports mirrors pkgImports for non-stdlib, non-core imports.
	externalImports := map[string]map[string]bool{}

	var fset token.FileSet
	err = filepath.WalkDir(coreRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if path != coreRoot && (strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") || name == "vendor" || name == "testdata") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".go") {
			return nil
		}
		relDir, err := filepath.Rel(coreRoot, filepath.Dir(path))
		if err != nil {
			return err
		}
		pkg := filepath.ToSlash(relDir)
		var f *ast.File
		f, parseErr := parser.ParseFile(&fset, path, nil, parser.ImportsOnly)
		if parseErr != nil {
			return fmt.Errorf("parse %s: %w", path, parseErr)
		}
		rep.Files++
		if pkgImports[pkg] == nil {
			pkgImports[pkg] = map[string]string{}
		}
		for _, imp := range f.Imports {
			impPath, err := strconv.Unquote(imp.Path.Value)
			if err != nil || impPath == "C" {
				continue // malformed import or the cgo pseudo-package
			}
			if _, ok := pkgImports[pkg][impPath]; !ok {
				pkgImports[pkg][impPath] = filepath.ToSlash(relDir) + "/" + d.Name()
			}
			if coreImport(mod, impPath) == "" && !isStdlib(impPath) {
				if externalImports[pkg] == nil {
					externalImports[pkg] = map[string]bool{}
				}
				externalImports[pkg][impPath] = true
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	rep.Packages = sortedKeys(pkgImports)
	graph := map[string][]string{} // core-relative package -> core packages it imports
	for _, pkg := range rep.Packages {
		imports := pkgImports[pkg]
		rule := matchRule(pkg)
		if rule == nil {
			rep.Violations = append(rep.Violations, Violation{
				Package: pkg,
				Reason:  "no dependency rule registered for this package; add one to architecture.Rules",
			})
		}
		for _, impPath := range sortedKeys(imports) {
			file := imports[impPath]
			if rel := coreImport(mod, impPath); rel != "" {
				graph[pkg] = append(graph[pkg], rel)
				if rule != nil && !allowed(rule, rel) {
					rep.Violations = append(rep.Violations, Violation{
						Package: pkg, File: file, Import: impPath,
						Reason: fmt.Sprintf("core import %q is not allowed by rule %q (%s)", rel, rule.Path, rule.Note),
					})
				}
			} else if isStdlib(impPath) {
				if prefix := deniedStdlib(impPath); prefix != "" {
					rep.Violations = append(rep.Violations, Violation{
						Package: pkg, File: file, Import: impPath,
						Reason: fmt.Sprintf("standard-library import %q is forbidden in core", prefix),
					})
				}
			} else if !denyExempt(pkg, impPath) {
				if seg := deniedSegment(impPath); seg != "" {
					rep.Violations = append(rep.Violations, Violation{
						Package: pkg, File: file, Import: impPath,
						Reason: fmt.Sprintf("import-path segment %q is forbidden in core; live, paper, runtime, execution and cmd stay outside core until an ADR admits them", seg),
					})
				}
				if marker := deniedExchangeMarker(impPath); marker != "" {
					rep.Violations = append(rep.Violations, Violation{
						Package: pkg, File: file, Import: impPath,
						Reason: fmt.Sprintf("import path matches exchange SDK marker %q; exchange access belongs in adapters outside core", marker),
					})
				}
			}
		}
		sort.Strings(graph[pkg])
	}

	for _, pkg := range rep.Packages {
		for _, to := range graph[pkg] {
			rep.Edges = append(rep.Edges, Edge{From: pkg, To: to})
		}
	}
	sort.Slice(rep.Edges, func(i, j int) bool {
		if rep.Edges[i].From != rep.Edges[j].From {
			return rep.Edges[i].From < rep.Edges[j].From
		}
		return rep.Edges[i].To < rep.Edges[j].To
	})
	for pkg, exts := range externalImports {
		rep.External[pkg] = sortedKeys(exts)
	}

	if cycle := findCycle(graph); cycle != nil {
		rep.Violations = append(rep.Violations, Violation{
			Package: cycle[0],
			Reason:  "import cycle: " + strings.Join(cycle, " -> "),
		})
	}
	return rep, nil
}

// coreImport returns the core-relative path of imp if imp belongs to the
// core module, and "" otherwise.
func coreImport(module, imp string) string {
	if imp == module {
		return ""
	}
	rel, ok := strings.CutPrefix(imp, module+"/")
	if !ok {
		return ""
	}
	return rel
}

// modulePath reads the module directive from go.mod at coreRoot.
func modulePath(coreRoot string) (string, error) {
	data, err := os.ReadFile(filepath.Join(coreRoot, "go.mod"))
	if err != nil {
		return "", fmt.Errorf("read go.mod: %w", err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if rest, ok := strings.CutPrefix(line, "module "); ok {
			if rest = strings.TrimSpace(rest); rest != "" {
				return rest, nil
			}
		}
	}
	return "", fmt.Errorf("no module directive in %s", filepath.Join(coreRoot, "go.mod"))
}

// isStdlib reports whether an import path refers to the standard library
// (the first path segment contains no dot).
func isStdlib(path string) bool {
	first := path
	if i := strings.IndexByte(path, '/'); i >= 0 {
		first = path[:i]
	}
	return !strings.Contains(first, ".")
}

func matchRule(pkg string) *Rule {
	for i := range Rules {
		r := &Rules[i]
		if r.Subtree {
			if pkg == r.Path || strings.HasPrefix(pkg, r.Path+"/") {
				return r
			}
		} else if pkg == r.Path {
			return r
		}
	}
	return nil
}

func allowed(rule *Rule, rel string) bool {
	for _, prefix := range rule.Allow {
		if rel == prefix || strings.HasPrefix(rel, prefix+"/") {
			return true
		}
	}
	return false
}

func deniedStdlib(path string) string {
	for _, prefix := range DeniedStdlibPrefixes {
		if path == prefix || strings.HasPrefix(path, prefix+"/") {
			return prefix
		}
	}
	return ""
}

func deniedSegment(path string) string {
	for _, seg := range strings.Split(path, "/") {
		for _, banned := range DeniedPathSegments {
			if seg == banned {
				return seg
			}
		}
	}
	return ""
}

func deniedExchangeMarker(path string) string {
	lower := strings.ToLower(path)
	for _, marker := range DeniedExchangeMarkers {
		if strings.Contains(lower, marker) {
			return marker
		}
	}
	return ""
}

func denyExempt(pkg, imp string) bool {
	for _, e := range DenyExceptions[pkg] {
		if e == imp {
			return true
		}
	}
	return false
}

// findCycle returns one import cycle in graph, or nil if the graph is
// acyclic. The cycle is written start -> ... -> start.
func findCycle(graph map[string][]string) []string {
	color := map[string]int{} // 0 unvisited, 1 in progress, 2 done
	stack := []string{}
	var cycle []string
	var visit func(n string)
	visit = func(n string) {
		color[n] = 1
		stack = append(stack, n)
		for _, m := range graph[n] {
			switch color[m] {
			case 0:
				visit(m)
				if cycle != nil {
					return
				}
			case 1:
				// Back edge to a node on the current stack.
				start := 0
				for i, s := range stack {
					if s == m {
						start = i
						break
					}
				}
				cycle = append(append([]string{}, stack[start:]...), m)
				return
			}
		}
		stack = stack[:len(stack)-1]
		color[n] = 2
	}
	for _, n := range sortedKeys(graph) {
		if color[n] == 0 {
			visit(n)
			if cycle != nil {
				return cycle
			}
		}
	}
	return nil
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
